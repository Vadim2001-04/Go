/**
 * CashCraft Google Sheets integration.
 *
 * Script Properties required:
 *   CASHCRAFT_API_URL  - e.g. https://your-domain.example
 *   CASHCRAFT_EMAIL    - CashCraft account email
 *   CASHCRAFT_PASSWORD - CashCraft account password
 *
 * Sheet layout:
 *   Transactions: Date | Amount | Category | Description | Status
 *   Report:       B1 = from date (YYYY-MM-DD), B2 = to date (YYYY-MM-DD)
 */
const CASHCRAFT = {
  transactionsSheet: 'Transactions',
  reportSheet: 'Report',
  tokenProperty: 'CASHCRAFT_ACCESS_TOKEN',
  tokenExpiryProperty: 'CASHCRAFT_TOKEN_EXPIRY'
};

function onOpen() {
  SpreadsheetApp.getUi()
    .createMenu('CashCraft')
    .addItem('Prepare sheets', 'setupCashCraftSheets')
    .addItem('Send selected transaction', 'sendSelectedTransaction')
    .addItem('Refresh report', 'refreshCashCraftReport')
    .addToUi();
}

function setupCashCraftSheets() {
  const ss = SpreadsheetApp.getActive();
  let transactions = ss.getSheetByName(CASHCRAFT.transactionsSheet);
  if (!transactions) transactions = ss.insertSheet(CASHCRAFT.transactionsSheet);
  transactions.getRange(1, 1, 1, 5)
    .setValues([['Date', 'Amount', 'Category', 'Description', 'Status']]);
  transactions.setFrozenRows(1);

  let report = ss.getSheetByName(CASHCRAFT.reportSheet);
  if (!report) report = ss.insertSheet(CASHCRAFT.reportSheet);
  report.getRange('A1:B2').setValues([
    ['From (YYYY-MM-DD)', new Date(new Date().getFullYear(), new Date().getMonth(), 1)],
    ['To (YYYY-MM-DD)', new Date()]
  ]);
  report.getRange('A4:A5').setValues([['Total expenses'], ['Updated at']]);
  report.getRange('B1:B2').setNumberFormat('yyyy-mm-dd');
  SpreadsheetApp.getUi().alert('CashCraft sheets are ready.');
}

function sendSelectedTransaction() {
  const sheet = SpreadsheetApp.getActive().getSheetByName(CASHCRAFT.transactionsSheet);
  if (!sheet) throw new Error('Run "Prepare sheets" first.');
  const row = sheet.getActiveRange().getRow();
  if (row < 2) throw new Error('Select a transaction row, not the header.');

  const [date, amount, category, description] = sheet.getRange(row, 1, 1, 4).getValues()[0];
  const payload = {
    date: Utilities.formatDate(new Date(date), Session.getScriptTimeZone(), 'yyyy-MM-dd'),
    amount: Number(amount),
    category: String(category || '').trim(),
    description: String(description || '').trim()
  };
  if (!payload.amount || payload.amount <= 0 || !payload.category) {
    throw new Error('The selected row needs a positive amount and a category.');
  }

  const response = cashcraftRequest_('/api/transactions', 'post', payload);
  sheet.getRange(row, 5).setValue('Sent: #' + response.id);
  SpreadsheetApp.getUi().alert('Transaction added to CashCraft.');
}

function refreshCashCraftReport() {
  const sheet = SpreadsheetApp.getActive().getSheetByName(CASHCRAFT.reportSheet);
  if (!sheet) throw new Error('Run "Prepare sheets" first.');
  const from = Utilities.formatDate(new Date(sheet.getRange('B1').getValue()), Session.getScriptTimeZone(), 'yyyy-MM-dd');
  const to = Utilities.formatDate(new Date(sheet.getRange('B2').getValue()), Session.getScriptTimeZone(), 'yyyy-MM-dd');
  const report = cashcraftRequest_('/api/reports/summary?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to), 'get');

  sheet.getRange('A4:B4').setValues([['Total expenses', report.total]]);
  sheet.getRange('A5:B5').setValues([['Updated at', new Date()]]);
  const rows = [['Category', 'Spent', 'Budget limit', 'Budget used (%)']];
  const categories = {};
  Object.keys(report.by_category || {}).forEach(function(category) { categories[category] = true; });
  Object.keys(report.budget_progress || {}).forEach(function(category) { categories[category] = true; });
  Object.keys(categories).sort().forEach(function(category) {
    const progress = (report.budget_progress || {})[category] || {};
    rows.push([category, (report.by_category || {})[category] || 0, progress.limit || 0, progress.percent || 0]);
  });
  sheet.getRange(7, 1, sheet.getMaxRows() - 6, 4).clearContent();
  sheet.getRange(7, 1, rows.length, 4).setValues(rows);
  sheet.getRange(8, 4, Math.max(rows.length - 1, 1), 1).setNumberFormat('0.00"%"');
  SpreadsheetApp.getUi().alert('Report updated.');
}

function cashcraftRequest_(path, method, payload) {
  const props = PropertiesService.getScriptProperties();
  const baseUrl = (props.getProperty('CASHCRAFT_API_URL') || '').replace(/\/+$/, '');
  if (!baseUrl) throw new Error('Set CASHCRAFT_API_URL in Apps Script project properties.');

  const token = getCashCraftToken_();
  const options = {
    method: method,
    contentType: 'application/json',
    headers: { Authorization: 'Bearer ' + token },
    muteHttpExceptions: true
  };
  if (payload) options.payload = JSON.stringify(payload);

  let response = UrlFetchApp.fetch(baseUrl + path, options);
  let code = response.getResponseCode();
  if (code === 401) {
    // The token may have been invalidated after a secret rotation or deployment.
    props.deleteProperty(CASHCRAFT.tokenProperty);
    props.deleteProperty(CASHCRAFT.tokenExpiryProperty);
    options.headers.Authorization = 'Bearer ' + getCashCraftToken_();
    response = UrlFetchApp.fetch(baseUrl + path, options);
    code = response.getResponseCode();
  }
  const body = response.getContentText();
  if (code < 200 || code >= 300) {
    throw new Error('CashCraft API returned HTTP ' + code + ': ' + body);
  }
  return body ? JSON.parse(body) : {};
}

function getCashCraftToken_() {
  const props = PropertiesService.getScriptProperties();
  const token = props.getProperty(CASHCRAFT.tokenProperty);
  const expiry = Number(props.getProperty(CASHCRAFT.tokenExpiryProperty) || 0);
  if (token && Date.now() < expiry - 60000) return token;

  const baseUrl = (props.getProperty('CASHCRAFT_API_URL') || '').replace(/\/+$/, '');
  const email = props.getProperty('CASHCRAFT_EMAIL');
  const password = props.getProperty('CASHCRAFT_PASSWORD');
  if (!baseUrl || !email || !password) {
    throw new Error('Set CASHCRAFT_API_URL, CASHCRAFT_EMAIL and CASHCRAFT_PASSWORD in Script Properties.');
  }
  const response = UrlFetchApp.fetch(baseUrl + '/api/auth/login', {
    method: 'post',
    contentType: 'application/json',
    payload: JSON.stringify({ email: email, password: password }),
    muteHttpExceptions: true
  });
  const code = response.getResponseCode();
  if (code !== 200) throw new Error('CashCraft login failed (HTTP ' + code + '): ' + response.getContentText());

  const auth = JSON.parse(response.getContentText());
  props.setProperty(CASHCRAFT.tokenProperty, auth.access_token);
  props.setProperty(CASHCRAFT.tokenExpiryProperty, String(Date.now() + auth.expires_in * 1000));
  return auth.access_token;
}
