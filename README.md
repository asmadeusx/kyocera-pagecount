# 🖨️ Kyocera PageCount

[![CI](https://github.com/asmadeusx/kyocera-pagecount/actions/workflows/ci.yml/badge.svg)](https://github.com/asmadeusx/kyocera-pagecount/actions/workflows/ci.yml)
[![Release](https://github.com/asmadeusx/kyocera-pagecount/actions/workflows/release.yml/badge.svg)](https://github.com/asmadeusx/kyocera-pagecount/actions/workflows/release.yml)
[![GitHub release (latest by date)](https://img.shields.io/github/v/release/asmadeusx/kyocera-pagecount)](https://github.com/asmadeusx/kyocera-pagecount/releases/latest)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0)

> ⚠️ **Disclaimer** / Дисклеймер  

> This application is an independent personal project and is **not affiliated with, endorsed by, or connected to Kyocera Corporation** in any way. "Kyocera" and all related product names, logos, and trademarks are property of Kyocera Corporation.

> Это приложение — независимый личный проект и **не связано с Kyocera Corporation**. "Kyocera" и все связанные названия продуктов, логотипы и торговые марки являются собственностью Kyocera Corporation.

---

## 📖 Описание

**Kyocera PageCount** — лёгкое desktop-приложение для мониторинга счётчиков страниц принтеров Kyocera по протоколу SNMP.

### Особенности

- 📡 **SNMP-опрос** — автоматическое получение счётчика страниц, имени и модели принтера
- 📊 **История показаний** — сохранение снимков счётчика с датами, отслеживание дельты
- ⚠️ **Пороги уведомлений** — настраиваемые warning/critical пороги с цветовой подсветкой
- 📄 **HTML-отчёты** — генерация стилизованных отчётов с поддержкой печати
- 🌙 **Тёмная тема** — светлая и тёмная темы с переключением в один клик
- 💾 **Портативный режим** — запуск с флешки без установки
- 🌐 **Локализация** — русский и английский языки

---

## 📸 Скриншоты

### Главное окно

![Главное окно](docs/img/hero-main-window.png)

### Добавление принтера

![Добавление принтера](docs/img/modal-add-printer.png)

### HTML-отчёт

![HTML-отчёт](docs/img/html-report.png)

---

## ⬇️ Установка

### Системные требования

- Windows 10/11 x64
- SNMP v2c на принтере (обычно включён по умолчанию)
- Сетевой доступ к принтеру (локальная сеть)

### Шаги установки

1. **Скачайте архив**  
   Загрузите последний релиз со страницы [GitHub Releases](https://github.com/asmadeusx/kyocera-pagecount/releases)

2. **Распакуйте**  
   Распакуйте архив в любую папку. Для портативного режима создайте файл `portable.flag` рядом с `kyocera-pagecount.exe`

3. **Запустите**  
   Дважды кликните по `kyocera-pagecount.exe`. При первом запуске Windows может показать предупреждение — нажмите "Подробнее" → "Выполнить в любом случае"

4. **Добавьте принтер**  
   Нажмите "+ Добавить принтер", введите IP-адрес, нажмите 🔍 для автозаполнения имени и модели

---

## 🔧 Настройка SNMP на принтере Kyocera

1. Откройте **Command Center RX** в браузере (`http://IP-принтера`)
2. Перейдите в **"Настройки управления"** → **"SNMP"**
3. Включите **SNMPv1/v2c**
4. Задайте **community string** (по умолчанию `public`)
5. **Важно:** заполните поле **sysName** — это имя принтера, которое будет отображаться в приложении
6. Нажмите **"Передать"**

---

## 📊 Использование

### Добавление принтера

1. Нажмите **"+ Добавить принтер"**
2. Введите IP-адрес (только локальные сети: `10.x.x.x`, `172.16-31.x.x`, `192.168.x.x`)
3. Нажмите **🔍** для автозаполнения имени и модели по SNMP
4. При необходимости настройте пороги уведомлений
5. Нажмите **"Сохранить"**

### Опрос принтеров

- **Обновить всё** — опрос всех принтеров в списке
- **🔄** у каждого принтера — опрос конкретного принтера
- Статусы: 🟢 OK / 🔴 Нет связи / ⚠️ Ошибка SNMP

### Экспорт отчёта

1. Нажмите **"📄 Экспорт HTML"**
2. Выберите место сохранения
3. Отчёт откроется в браузере (опционально)

### Горячие клавиши

- `Ctrl+N` — добавить принтер
- `Ctrl+R` — обновить всё
- `Ctrl+E` — экспорт HTML
- `Ctrl+C` — копировать таблицу в буфер обмена
- `Escape` — закрыть модальное окно

---

## 🌐 Локализация

Приложение поддерживает два языка:
- 🇷🇺 **Русский** (по умолчанию)
- 🇬🇧 **English**

Переключение в **Настройки** → **Язык / Language**.

---

## 🎨 Темы

- 🌙 **Тёмная тема** (по умолчанию)
- ☀️ **Светлая тема**

Переключение кнопкой в тулбаре или в **Настройки** → **Тема**.

---

## 💾 Портативный режим

Для запуска без установки:

1. Создайте файл `portable.flag` рядом с `kyocera-pagecount.exe`
2. Конфиг будет храниться в папке с приложением (а не в `%APPDATA%`)
3. Можно запускать с флешки

---

## 📁 Структура проекта

```
kyocera-pagecount/
├── .github/workflows/      # GitHub Actions (CI, Release, Pages)
├── assets/                 # Иконки приложения
├── build/windows/          # Иконка для Windows (.exe)
├── cmd/testsnmp/           # Консольная утилита для диагностики SNMP
├── docs/                   # Лендинг (GitHub Pages)
│   ├── css/
│   ├── img/                # Скриншоты приложения
│   └── js/
├── frontend/               # UI приложения (Wails)
│   ├── css/
│   └── js/
├── internal/               # Go-код (ядро приложения)
│   ├── i18n/               # Локализация
│   ├── logger/             # Логирование
│   ├── report/             # Генерация HTML-отчётов
│   ├── snmp/               # SNMP-клиент
│   └── storage/            # Хранение данных (JSON)
├── app.go                  # Биндинги Wails (Go ↔ JS)
├── main.go                 # Точка входа
└── wails.json              # Конфигурация Wails
```

## 🛠 Разработка

### Требования

- Go 1.24+
- Node.js 20+
- Wails CLI v2.17+

### Сборка

```powershell
# Установка зависимостей
go mod download

# Установка Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Режим разработки (hot reload)
wails dev

# Продакшен-сборка
wails build -clean
```

## Тесты

```powershell
go test ./... -v
```

## Лицензия
GNU GPLv3 — см. файл LICENSE