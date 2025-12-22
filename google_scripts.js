const BASE_URL = "https://mariian-finance.loca.lt";

function makeRequest(endpoint, method, payload, skipAuth = false) {
  const options = {
    'method': method,
    'contentType': 'application/json',
    'muteHttpExceptions': true,
    'headers': {
      'ngrok-skip-browser-warning': 'true'
    }
  };
  
  if (!skipAuth) {
    const token = PropertiesService.getScriptProperties().getProperty('JWT_TOKEN');
    if (token) {
      options.headers['Authorization'] = 'Bearer ' + token;
    }
  }
  
  if (payload) {
    options.payload = JSON.stringify(payload);
  }
  
  try {
    const response = UrlFetchApp.fetch(BASE_URL + endpoint, options);
    const responseCode = response.getResponseCode();
    const responseText = response.getContentText();
    
    return {
      code: responseCode,
      text: responseText,
      json: function() {
        try {
          return JSON.parse(this.text);
        } catch(e) {
          console.error("JSON parse error:", e.message);
          return null;
        }
      },
      isSuccess: function() {
        return this.code >= 200 && this.code < 300;
      }
    };
  } catch (e) {
    console.error("Request failed:", e.message);
    return {
      code: 0,
      text: e.message,
      json: function() { return null; },
      isSuccess: function() { return false; }
    };
  }
}

function onOpen() {
  const ui = SpreadsheetApp.getUi();
  ui.createMenu('Трекинг')
    .addItem('Регистрация', 'registerUser')
    .addItem('Войти', 'loginUser')
    .addItem('Отправить строку', 'sendTransaction')
    .addItem('Выйти', 'logoutUser')
    .addSeparator()
    .addItem('Получить отчет', 'getReport')
    .addItem('Установить бюджет', 'setBudget')
    .addItem('Получить бюджет', 'getBudgets')
    .addToUi();
}

function registerUser() {
  const ui = SpreadsheetApp.getUi();
  const email = ui.prompt('Регистрация', 'Введите Email:', ui.ButtonSet.OK).getResponseText();
  const pass = ui.prompt('Регистрация', 'Введите Пароль:', ui.ButtonSet.OK).getResponseText();

  if (!email || !pass) return;

  const payload = {
    email: email,
    password: pass
  };

  const response = makeRequest("/register", "POST", payload, true);
  
  if (!response.isSuccess()) {
    ui.alert("Ошибка регистрации: " + response.text);
    return;
  }
  
  const json = response.json();
  if (json && json.userId) {
    ui.alert("Успешная регистрация! User ID: " + json.userId);
  } else {
    ui.alert("Ответ сервера: " + response.text);
  }
}

function loginUser() {
  const ui = SpreadsheetApp.getUi();
  const email = ui.prompt('Вход', 'Введите Email:', ui.ButtonSet.OK).getResponseText();
  const pass = ui.prompt('Вход', 'Введите Пароль:', ui.ButtonSet.OK).getResponseText();

  if (!email || !pass) return;

  const payload = {
    email: email,
    password: pass
  };

  const response = makeRequest("/login", "POST", payload, true);
  
  if (!response.isSuccess()) {
    ui.alert("Ошибка входа: " + response.text);
    return;
  }
  
  const json = response.json();
  if (json && json.token) {
    PropertiesService.getScriptProperties().setProperty('JWT_TOKEN', json.token);
    ui.alert("Успешный вход! Токен сохранен.");
  } else {
    ui.alert("Ошибка входа: " + response.text);
  }
}

function sendTransaction() {
  const sheet = SpreadsheetApp.getActiveSpreadsheet().getActiveSheet();
  const ui = SpreadsheetApp.getUi();
  
  const row = sheet.getActiveCell().getRow();
  
  const token = PropertiesService.getScriptProperties().getProperty('JWT_TOKEN');
  if (!token) { 
    ui.alert("Сначала войдите в систему!"); 
    return; 
  }

  const amount = sheet.getRange(row, 1).getValue();
  const category = sheet.getRange(row, 2).getValue();
  const desc = sheet.getRange(row, 3).getValue();

  if (amount === "" || category === "") {
    ui.alert("Заполните Сумму и Категорию!");
    return;
  }

  const payload = {
    amount: parseFloat(amount),
    category: category.toString(),
    description: desc.toString()
  };

  const response = makeRequest("/transaction", "POST", payload);
  const cellStatus = sheet.getRange(row, 4);

  if (!response.isSuccess()) {
    cellStatus.setValue("Ошибка HTTP " + response.code + ": " + response.text);
    cellStatus.setFontColor("red");
    return;
  }

  const json = response.json();
  if (!json) {
    cellStatus.setValue("Ошибка чтения ответа сервера");
    cellStatus.setFontColor("red");
    return;
  }

  if (json.success === true) {
    cellStatus.setValue("✅ " + new Date().toLocaleTimeString());
    cellStatus.setFontColor("green");
    
    // Опционально: очистить строку после успешной отправки
    // sheet.getRange(row, 1, 1, 3).clearContent();
  } else {
    cellStatus.setValue("❌ " + (json.message || "Ошибка"));
    cellStatus.setFontColor("red");
    cellStatus.setWrap(true);
    ui.alert("ОТКАЗ: " + json.message);
  }
}

function getReport() {
  const ui = SpreadsheetApp.getUi();
  const token = PropertiesService.getScriptProperties().getProperty('JWT_TOKEN');

  if (!token) {
    ui.alert("Сначала войдите в систему!");
    return;
  }

  const response = makeRequest("/report", "GET", null);
  
  if (!response.isSuccess()) {
    ui.alert("Ошибка: " + response.text);
    return;
  }

  const json = response.json();
  if (!json) {
    ui.alert("Ошибка чтения отчета");
    return;
  }

  const cats = json.byCategory || {};
  let msg = "ВАШИ ТРАТЫ:\n\n";
  let total = 0;

  for (let key in cats) {
    msg += key + ": " + cats[key] + " руб.\n";
    total += cats[key];
  }

  msg += "\nИТОГО: " + total + " руб.";
  ui.alert(msg);
}

function setBudget() {
  const ui = SpreadsheetApp.getUi();
  const token = PropertiesService.getScriptProperties().getProperty('JWT_TOKEN');
  if (!token) { 
    ui.alert("Войдите!"); 
    return; 
  }

  const cat = ui.prompt('Бюджет', 'Категория (например, Еда):', ui.ButtonSet.OK).getResponseText();
  const limit = ui.prompt('Бюджет', 'Лимит (сумма):', ui.ButtonSet.OK).getResponseText();
  
  if (!cat || !limit) return;

  const payload = { 
    category: cat, 
    limitAmount: parseFloat(limit) 
  };
  
  const response = makeRequest("/set_budget", "POST", payload);
  
  if (!response.isSuccess()) {
    ui.alert("Ошибка: " + response.text);
    return;
  }
  
  const json = response.json();
  if (json && json.success === true) {
    ui.alert("Бюджет установлен!");
  } else {
    ui.alert("Ошибка: " + (json ? json.message : response.text));
  }
}

function getBudgets() {
  const ui = SpreadsheetApp.getUi();
  const token = PropertiesService.getScriptProperties().getProperty('JWT_TOKEN');
  if (!token) {
    ui.alert("Сначала войдите в систему!");
    return;
  }

  const response = makeRequest("/get_budgets", "GET", null);
  
  if (!response.isSuccess()) {
    ui.alert("Ошибка: " + response.text);
    return;
  }
  
  const json = response.json();
  if (!json) {
    ui.alert("Ошибка чтения бюджетов");
    return;
  }
  
  let msg = "БЮДЖЕТЫ:\n";
  if (json.budgets && json.budgets.length > 0) {
    json.budgets.forEach(b => {
      msg += `${b.category}: ${b.limitAmount} р.\n`;
    });
  } else {
    msg += "Нет бюджетов";
  }
  ui.alert(msg);
}

function logoutUser() {
  const ui = SpreadsheetApp.getUi();
  const token = PropertiesService.getScriptProperties().getProperty('JWT_TOKEN');
  if (!token) { 
    ui.alert("Вы и так не вошли."); 
    return; 
  }

  const response = makeRequest("/logout", "POST", null);
  
  if (!response.isSuccess()) {
    ui.alert("Ошибка выхода: " + response.text);
    return;
  }
  
  const json = response.json();
  if (json && json.success === true) {
    PropertiesService.getScriptProperties().deleteProperty('JWT_TOKEN');
    ui.alert("Вы успешно вышли. Старый токен больше не сработает.");
  } else {
    ui.alert("Ошибка выхода: " + (json ? json.message : response.text));
  }
}

// ==================== ДОПОЛНИТЕЛЬНАЯ ФУНКЦИЯ ====================
// Автоматическая отправка при изменении строки (опционально)
function onEdit(e) {
  // Раскомментируйте при необходимости
  /*
  const sheet = e.source.getActiveSheet();
  const row = e.range.getRow();
  const col = e.range.getColumn();
  
  // Автоматически отправляем если изменили сумму (колонка A) или категорию (колонка B)
  if ((col === 1 || col === 2) && row > 1) {
    const amount = sheet.getRange(row, 1).getValue();
    const category = sheet.getRange(row, 2).getValue();
    
    if (amount && category) {
      Utilities.sleep(1000); // Даём время закончить ввод
      sendTransaction(); // Отправляем текущую активную строку
    }
  }
  */
}