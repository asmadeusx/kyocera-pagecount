// Переводы
const translations = {
    ru: {
        nav_features: 'Возможности',
        nav_install: 'Установка',
        nav_faq: 'FAQ',
        nav_download: 'Скачать',
        hero_title: 'Мониторинг счётчиков страниц принтеров Kyocera',
        hero_subtitle: 'Лёгкое desktop-приложение для учёта печати по SNMP. Без облаков, без подписок, полный контроль.',
        hero_download: '⬇ Скачать последнюю версию',
        hero_github: '⭐ GitHub',
        features_title: 'Возможности',
        feature_snmp_title: 'SNMP-опрос',
        feature_snmp_desc: 'Автоматическое получение счётчика страниц, имени и модели принтера по стандартному протоколу SNMP v2c',
        feature_history_title: 'История показаний',
        feature_history_desc: 'Сохранение снимков счётчика с датами. Отслеживание дельты между опросами',
        feature_thresholds_title: 'Пороги уведомлений',
        feature_thresholds_desc: 'Настраиваемые пороги warning/critical. Цветовая подсветка в таблице и отчёте',
        feature_report_title: 'HTML-отчёты',
        feature_report_desc: 'Генерация стилизованных отчётов с поддержкой печати. Экспорт в один клик',
        feature_theme_title: 'Тёмная тема',
        feature_theme_desc: 'Светлая и тёмная темы. Переключение в один клик. Запоминание выбора',
        feature_portable_title: 'Портативный режим',
        feature_portable_desc: 'Запуск с флешки без установки. Конфиг хранится рядом с приложением',
        screenshots_title: 'Скриншоты',
        screenshot_main: 'Главное окно приложения',
        screenshot_add: 'Добавление принтера с автозаполнением',
        screenshot_report: 'HTML-отчёт для печати',
        install_title: 'Установка',
        install_step1_title: 'Скачайте архив',
        install_step1_desc: 'Загрузите последний релиз со страницы <a href="https://github.com/asmadeusx/kyocera-pagecount/releases">GitHub Releases</a>',
        install_step2_title: 'Распакуйте',
        install_step2_desc: 'Распакуйте архив в любую папку. Для портативного режима создайте файл <code>portable.flag</code> рядом с <code>kyocera-pagecount.exe</code>',
        install_step3_title: 'Запустите',
        install_step3_desc: 'Дважды кликните по <code>kyocera-pagecount.exe</code>. При первом запуске Windows может показать предупреждение — нажмите "Подробнее" → "Выполнить в любом случае"',
        install_step4_title: 'Добавьте принтер',
        install_step4_desc: 'Нажмите "+ Добавить принтер", введите IP-адрес, нажмите 🔍 для автозаполнения имени и модели',
        requirements_title: 'Системные требования',
        req_os: 'Windows 10/11 x64',
        req_snmp: 'SNMP v2c на принтере (обычно включён по умолчанию)',
        req_network: 'Сетевой доступ к принтеру (локальная сеть)',
        faq_title: 'Часто задаваемые вопросы',
        faq_q1: 'Работает ли с принтерами других производителей?',
        faq_a1: 'Приложение разработано и тестировалось на принтерах Kyocera (ECOSYS M2040dn). Теоретически может работать с другими вендорами, использующими стандартный Printer MIB (RFC 3805), но это не гарантируется.',
        faq_q2: 'Какой OID используется для счётчика страниц?',
        faq_a2: 'Используется стандартный OID <code>1.3.6.1.2.1.43.10.2.1.4.1.1</code> (prtMarkerLifeCount) из Printer MIB. Это общий счётчик всех отпечатанных страниц.',
        faq_q3: 'Где хранятся настройки?',
        faq_a3: 'По умолчанию: <code>%APPDATA%\\KyoceraPageCount\\config.json</code>. В портативном режиме (при наличии файла <code>portable.flag</code>): в папке с приложением.',
        faq_q4: 'Как включить SNMP на принтере Kyocera?',
        faq_a4: 'Откройте Command Center RX в браузере (http://IP-принтера), перейдите в "Настройки управления" → "SNMP", включите SNMPv1/v2c и задайте community string (по умолчанию <code>public</code>). Также заполните поле <strong>sysName</strong> — это имя принтера, которое будет отображаться в приложении.',
        faq_q5: 'Приложение бесплатное?',
        faq_a5: 'Да, проект полностью бесплатный и распространяется под лицензией GNU GPLv3. Исходный код доступен на GitHub.',
        footer_github: 'GitHub',
        footer_releases: 'Releases',
        footer_license: 'Лицензия',
        disclaimer: 'Kyocera PageCount — независимый проект. Kyocera® является зарегистрированной торговой маркой Kyocera Corporation.',
    },
    en: {
        nav_features: 'Features',
        nav_install: 'Install',
        nav_faq: 'FAQ',
        nav_download: 'Download',
        hero_title: 'Kyocera Printer Page Count Monitoring',
        hero_subtitle: 'Lightweight desktop app for print accounting via SNMP. No cloud, no subscriptions, full control.',
        hero_download: '⬇ Download latest version',
        hero_github: '⭐ GitHub',
        features_title: 'Features',
        feature_snmp_title: 'SNMP Polling',
        feature_snmp_desc: 'Automatic retrieval of page count, name, and model via standard SNMP v2c protocol',
        feature_history_title: 'History Tracking',
        feature_history_desc: 'Save counter snapshots with dates. Track delta between polls',
        feature_thresholds_title: 'Threshold Alerts',
        feature_thresholds_desc: 'Configurable warning/critical thresholds. Color highlighting in table and report',
        feature_report_title: 'HTML Reports',
        feature_report_desc: 'Generate styled reports with print support. One-click export',
        feature_theme_title: 'Dark Theme',
        feature_theme_desc: 'Light and dark themes. One-click toggle. Remember selection',
        feature_portable_title: 'Portable Mode',
        feature_portable_desc: 'Run from USB without installation. Config stored next to app',
        screenshots_title: 'Screenshots',
        screenshot_main: 'Main application window',
        screenshot_add: 'Adding printer with auto-fill',
        screenshot_report: 'HTML report for printing',
        install_title: 'Installation',
        install_step1_title: 'Download archive',
        install_step1_desc: 'Get the latest release from <a href="https://github.com/asmadeusx/kyocera-pagecount/releases">GitHub Releases</a>',
        install_step2_title: 'Extract',
        install_step2_desc: 'Extract archive to any folder. For portable mode, create <code>portable.flag</code> file next to <code>kyocera-pagecount.exe</code>',
        install_step3_title: 'Run',
        install_step3_desc: 'Double-click <code>kyocera-pagecount.exe</code>. On first run, Windows may show a warning — click "More info" → "Run anyway"',
        install_step4_title: 'Add printer',
        install_step4_desc: 'Click "+ Add Printer", enter IP address, click 🔍 to auto-fill name and model',
        requirements_title: 'System Requirements',
        req_os: 'Windows 10/11 x64',
        req_snmp: 'SNMP v2c on printer (usually enabled by default)',
        req_network: 'Network access to printer (local network)',
        faq_title: 'Frequently Asked Questions',
        faq_q1: 'Does it work with other printer brands?',
        faq_a1: 'The app is developed and tested on Kyocera printers (ECOSYS M2040dn). It may theoretically work with other vendors using standard Printer MIB (RFC 3805), but this is not guaranteed.',
        faq_q2: 'Which OID is used for page count?',
        faq_a2: 'Uses standard OID <code>1.3.6.1.2.1.43.10.2.1.4.1.1</code> (prtMarkerLifeCount) from Printer MIB. This is the total count of all printed pages.',
        faq_q3: 'Where are settings stored?',
        faq_a3: 'By default: <code>%APPDATA%\\KyoceraPageCount\\config.json</code>. In portable mode (with <code>portable.flag</code> file): in the app folder.',
        faq_q4: 'How to enable SNMP on Kyocera printer?',
        faq_a4: 'Open Command Center RX in browser (http://printer-IP), go to "Management Settings" → "SNMP", enable SNMPv1/v2c and set community string (default <code>public</code>). Also fill in the <strong>sysName</strong> field — this is the printer name that will be displayed in the application.',
        faq_q5: 'Is the app free?',
        faq_a5: 'Yes, the project is completely free and distributed under GNU GPLv3 license. Source code is available on GitHub.',
        footer_github: 'GitHub',
        footer_releases: 'Releases',
        footer_license: 'License',
        disclaimer: 'Kyocera PageCount is an independent project. Kyocera® is a registered trademark of Kyocera Corporation.',
    }
};

let currentLang = 'ru';
let currentTheme = 'dark';

// Инициализация
document.addEventListener('DOMContentLoaded', () => {
    // Загрузка сохранённых настроек
    const savedLang = localStorage.getItem('lang');
    const savedTheme = localStorage.getItem('theme');
    
    if (savedLang) currentLang = savedLang;
    if (savedTheme) currentTheme = savedTheme;
    
    applyTheme(currentTheme);
    applyLanguage(currentLang);
    
    // Обработчики
    document.getElementById('theme-toggle').addEventListener('click', toggleTheme);
    document.getElementById('lang-toggle').addEventListener('click', toggleLanguage);
});

// Переключение темы
function toggleTheme() {
    currentTheme = currentTheme === 'dark' ? 'light' : 'dark';
    applyTheme(currentTheme);
    localStorage.setItem('theme', currentTheme);
}

// Применение темы
function applyTheme(theme) {
    document.documentElement.setAttribute('data-theme', theme);
    document.getElementById('theme-toggle').textContent = theme === 'dark' ? '☀️' : '🌙';
}

// Переключение языка
function toggleLanguage() {
    currentLang = currentLang === 'ru' ? 'en' : 'ru';
    applyLanguage(currentLang);
    localStorage.setItem('lang', currentLang);
}

// Применение языка
function applyLanguage(lang) {
    const t = translations[lang];
    document.querySelectorAll('[data-i18n]').forEach(el => {
        const key = el.getAttribute('data-i18n');
        if (t[key]) {
            if (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA') {
                el.placeholder = t[key];
            } else {
                el.innerHTML = t[key];
            }
        }
    });
    document.getElementById('lang-toggle').textContent = lang === 'ru' ? '🌐 EN' : '🌐 RU';
    document.documentElement.lang = lang;
}