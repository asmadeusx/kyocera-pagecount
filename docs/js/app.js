const translations = {
    ru: {
        nav_features: 'Возможности',
        nav_timeline: 'Темпы печати',
        nav_install: 'Установка',
        nav_faq: 'FAQ',
        nav_download: 'Скачать',
        hero_title: 'Мониторинг счётчиков страниц принтеров Kyocera',
        hero_subtitle: 'Лёгкое desktop-приложение для учёта печати по SNMP: темпы печати по дням, пороги, отчёты. Без облаков и подписок.',
        hero_download: '⬇ Скачать последнюю версию',
        hero_github: '⭐ GitHub',
        timeline_title: 'Темпы печати — по дням, наглядно',
        timeline_lead: 'Последние 5 дней опросов — отдельными колонками: значение счётчика на тот день и прирост относительно предыдущего дня с данными.',
        timeline_th_printer: 'Принтер',
        timeline_note: 'Пример таблицы. В приложении колонки строятся по вашим реальным опросам.',
        timeline_p1: 'Колонка «Счётчик» всегда показывает текущее значение; колонки-даты — историю последних 5 дней опросов с ротацией.',
        timeline_p2: 'Прирост считается относительно предыдущего дня с опросом: при пропусках это прирост за весь промежуток, а не за сутки.',
        timeline_p3: 'Несколько опросов в один день — одна колонка (последний снимок дня). День без данных у принтера — прочерк.',
        features_title: 'Возможности',
        f_snmp_t: 'SNMP-опрос и автозаполнение',
        f_snmp_d: 'Счётчик, имя и модель по SNMP v2c. Кнопка 🔍 заполняет имя и модель прямо в форме добавления принтера.',
        f_timeline_t: 'Колонки-даты',
        f_timeline_d: 'Последние 5 дней опросов отдельными колонками: значение и прирост (+N). В приложении, отчёте и буфере обмена.',
        f_comment_t: 'Комментарии и ручные поля',
        f_comment_d: 'Статичная заметка к принтеру (кабинет, тонер). Введённые вручную имя и модель не затираются опросом.',
        f_status_t: 'Честные статусы',
        f_status_d: '«Требует обновления» при загрузке, «OK» или «Ошибка» после опроса. Приложение не выдаёт старые данные за свежие.',
        f_thresholds_t: 'Пороги уведомлений',
        f_thresholds_d: 'Настраиваемые warning/critical пороги с цветовой подсветкой строк в таблице и в отчёте.',
        f_report_t: 'HTML-отчёты под печать',
        f_report_d: 'Стилизованный отчёт с колонками-датами; при печати — альбомный A4 и светлая тема. Экспорт в один клик.',
        f_theme_t: 'Темы и локализация',
        f_theme_d: 'Тёмная тема по умолчанию, светлая переключением. Русский и английский языки интерфейса и лендинга.',
        f_portable_t: 'Портативный режим',
        f_portable_d: 'Файл portable.flag рядом с .exe — конфиг и лог в папке приложения. Запуск с флешки без установки.',
        screenshots_title: 'Скриншоты',
        shot_main: 'Главное окно: колонки-даты, статусы, комментарии',
        shot_add: 'Форма принтера: автозаполнение, комментарий, пороги',
        shot_report: 'HTML-отчёт с колонками-датами',
        install_title: 'Установка',
        inst1_t: 'Скачайте архив',
        inst1_d: 'Последний релиз — на странице <a href="https://github.com/asmadeusx/kyocera-pagecount/releases">GitHub Releases</a>.',
        inst2_t: 'Распакуйте',
        inst2_d: 'В любую папку. Для портативного режима создайте пустой файл <code>portable.flag</code> рядом с <code>kyocera-pagecount.exe</code>.',
        inst3_t: 'Запустите',
        inst3_d: 'Двойной клик по <code>kyocera-pagecount.exe</code>. При предупреждении SmartScreen: «Подробнее» → «Выполнить в любом случае».',
        inst4_t: 'Добавьте принтер',
        inst4_d: '«+ Добавить принтер» → IP → 🔍 для автозаполнения имени и модели → «Сохранить». Имя берётся из поля sysName принтера.',
        req_title: 'Системные требования',
        req_os: 'Windows 10/11 x64',
        req_snmp: 'SNMP v2c на принтере (обычно включён по умолчанию)',
        req_net: 'Сетевой доступ к принтеру (локальная сеть)',
        req_sysname: 'Заполненное поле sysName в настройках SNMP принтера',
        faq_title: 'Часто задаваемые вопросы',
        faq_q1: 'Что означают колонки с датами и числа в скобках?',
        faq_a1: 'Это последние 5 дней, в которые выполнялся опрос. В ячейке — значение счётчика на тот день и прирост (+N) относительно предыдущей колонки с данными. При пропусках дней прирост считается за весь промежуток между опросами.',
        faq_q2: 'Почему у части принтеров колонок меньше пяти?',
        faq_a2: 'Колонки строятся по дням опросов. Принтер, добавленный недавно, ещё не накопил историю — недостающие дни показаны прочерком. Со временем окно выровняется до пяти колонок; далее старые дни будут ротироваться.',
        faq_q3: 'Почему статус «Требует обновления», хотя данные есть?',
        faq_a3: 'При загрузке из конфига приложение не знает, доступен ли принтер сейчас. Статус «Требует обновления» означает: данные есть, но не подтверждены опросом в текущем запуске. После «Обновить всё» статус станет «OK» или «Ошибка».',
        faq_q4: 'Можно ли задать имя и модель вручную?',
        faq_a4: 'Да. Введённые вручную имя и модель фиксируются и не перезаписываются SNMP-опросом — полезно для старых моделей, где SNMP отдаёт общее описание. Пустые поля считаются авто и обновляются при опросах.',
        faq_q5: 'Работает ли с принтерами других производителей?',
        faq_a5: 'Приложение разработано и тестировалось на Kyocera (ECOSYS M2040dn, FS-4200DN, P3050dn и др.). Теоретически возможны другие вендоры со стандартным Printer MIB (RFC 3805), но это не гарантируется.',
        faq_q6: 'Какой OID используется для счётчика страниц?',
        faq_a6: 'Стандартный <code>1.3.6.1.2.1.43.10.2.1.4.1.1</code> (prtMarkerLifeCount) из Printer MIB — общий счётчик всех отпечатанных страниц, включая копии.',
        faq_q7: 'Где хранятся настройки и как включить SNMP на принтере?',
        faq_a7: 'Конфиг: <code>%APPDATA%\\KyoceraPageCount\\config.json</code>, либо папка приложения при наличии <code>portable.flag</code>. SNMP включается в Command Center RX: «Настройки управления» → «SNMP» → SNMPv1/v2c + community; там же заполните <strong>sysName</strong> — это имя принтера в приложении.',
        faq_q8: 'Приложение бесплатное?',
        faq_a8: 'Да, полностью бесплатное, лицензия GNU GPLv3. Исходный код открыт на GitHub.',
        footer_github: 'GitHub',
        footer_releases: 'Releases',
        footer_license: 'Лицензия',
        disclaimer: 'Kyocera PageCount — независимый проект. Kyocera® является зарегистрированной торговой маркой Kyocera Corporation.'
    },
    en: {
        nav_features: 'Features',
        nav_timeline: 'Print rates',
        nav_install: 'Install',
        nav_faq: 'FAQ',
        nav_download: 'Download',
        hero_title: 'Kyocera printer page count monitoring',
        hero_subtitle: 'Lightweight desktop app for SNMP print accounting: per-day print rates, thresholds, reports. No cloud, no subscriptions.',
        hero_download: '⬇ Download latest version',
        hero_github: '⭐ GitHub',
        timeline_title: 'Print rates — day by day, at a glance',
        timeline_lead: 'The last 5 poll days as separate columns: the counter value on that day plus the increase versus the previous day with data.',
        timeline_th_printer: 'Printer',
        timeline_note: 'Sample table. In the app the columns are built from your real polls.',
        timeline_p1: 'The "Counter" column always shows the current value; date columns keep the last 5 poll days with rotation.',
        timeline_p2: 'The increase is measured against the previous day with a poll: with gaps it covers the whole interval, not a single day.',
        timeline_p3: 'Several polls in one day collapse into one column (last snapshot of the day). A day without data for a printer shows a dash.',
        features_title: 'Features',
        f_snmp_t: 'SNMP polling & auto-fill',
        f_snmp_d: 'Counter, name and model via SNMP v2c. The 🔍 button fills name and model right in the add-printer form.',
        f_timeline_t: 'Date columns',
        f_timeline_d: 'Last 5 poll days as columns: value and increase (+N). In the app, the report and the clipboard.',
        f_comment_t: 'Comments & manual fields',
        f_comment_d: 'A static note per printer (room, toner). Manually entered name and model are never overwritten by polls.',
        f_status_t: 'Honest statuses',
        f_status_d: '"Needs refresh" on load, "OK" or "Error" after a poll. Stale data is never presented as fresh.',
        f_thresholds_t: 'Threshold alerts',
        f_thresholds_d: 'Configurable warning/critical thresholds with row highlighting in the table and the report.',
        f_report_t: 'Print-ready HTML reports',
        f_report_d: 'Styled report with date columns; landscape A4 and light theme when printed. One-click export.',
        f_theme_t: 'Themes & localization',
        f_theme_d: 'Dark theme by default, light on toggle. Russian and English in the app and on this page.',
        f_portable_t: 'Portable mode',
        f_portable_d: 'A portable.flag file next to the .exe keeps config and log in the app folder. Run from a USB stick.',
        screenshots_title: 'Screenshots',
        shot_main: 'Main window: date columns, statuses, comments',
        shot_add: 'Printer form: auto-fill, comment, thresholds',
        shot_report: 'HTML report with date columns',
        install_title: 'Installation',
        inst1_t: 'Download the archive',
        inst1_d: 'Latest release on the <a href="https://github.com/asmadeusx/kyocera-pagecount/releases">GitHub Releases</a> page.',
        inst2_t: 'Extract',
        inst2_d: 'To any folder. For portable mode create an empty <code>portable.flag</code> file next to <code>kyocera-pagecount.exe</code>.',
        inst3_t: 'Run',
        inst3_d: 'Double-click <code>kyocera-pagecount.exe</code>. If SmartScreen warns: "More info" → "Run anyway".',
        inst4_t: 'Add a printer',
        inst4_d: '"+ Add printer" → IP → 🔍 to auto-fill name and model → "Save". The name comes from the printer\'s sysName field.',
        req_title: 'System requirements',
        req_os: 'Windows 10/11 x64',
        req_snmp: 'SNMP v2c on the printer (usually enabled by default)',
        req_net: 'Network access to the printer (local network)',
        req_sysname: 'Filled sysName field in the printer SNMP settings',
        faq_title: 'Frequently asked questions',
        faq_q1: 'What do the date columns and the numbers in brackets mean?',
        faq_a1: 'They are the last 5 days on which a poll ran. Each cell holds the counter value for that day plus the increase (+N) versus the previous column with data. With skipped days the increase covers the whole interval between polls.',
        faq_q2: 'Why do some printers have fewer than five columns?',
        faq_a2: 'Columns are built from poll days. A recently added printer has not accumulated history yet — missing days show a dash. Over time the window fills to five columns; older days then rotate out.',
        faq_q3: 'Why "Needs refresh" when data exists?',
        faq_a3: 'On load from config the app cannot know whether the printer is reachable now. "Needs refresh" means data exists but was not confirmed by a poll in this session. After "Refresh all" the status becomes "OK" or "Error".',
        faq_q4: 'Can I set name and model manually?',
        faq_a4: 'Yes. Manually entered name and model are fixed and never overwritten by SNMP polls — useful for older models where SNMP returns a generic description. Empty fields are treated as auto and refresh on polls.',
        faq_q5: 'Does it work with other printer brands?',
        faq_a5: 'Developed and tested on Kyocera (ECOSYS M2040dn, FS-4200DN, P3050dn and others). Other vendors with standard Printer MIB (RFC 3805) may work in theory, but this is not guaranteed.',
        faq_q6: 'Which OID is used for the page count?',
        faq_a6: 'The standard <code>1.3.6.1.2.1.43.10.2.1.4.1.1</code> (prtMarkerLifeCount) from Printer MIB — the total of all printed pages, including copies.',
        faq_q7: 'Where is config stored and how do I enable SNMP on the printer?',
        faq_a7: 'Config: <code>%APPDATA%\\KyoceraPageCount\\config.json</code>, or the app folder when <code>portable.flag</code> exists. Enable SNMP in Command Center RX: "Management Settings" → "SNMP" → SNMPv1/v2c + community; also fill <strong>sysName</strong> there — it is the printer name shown in the app.',
        faq_q8: 'Is the app free?',
        faq_a8: 'Yes, completely free under GNU GPLv3. Source code is open on GitHub.',
        footer_github: 'GitHub',
        footer_releases: 'Releases',
        footer_license: 'License',
        disclaimer: 'Kyocera PageCount is an independent project. Kyocera® is a registered trademark of Kyocera Corporation.'
    }
};

let currentLang = 'ru';
let currentTheme = 'dark';

document.addEventListener('DOMContentLoaded', () => {
    const savedLang = localStorage.getItem('lang');
    const savedTheme = localStorage.getItem('theme');
    if (savedLang === 'ru' || savedLang === 'en') currentLang = savedLang;
    if (savedTheme === 'light' || savedTheme === 'dark') currentTheme = savedTheme;

    applyTheme(currentTheme);
    applyLanguage(currentLang);

    document.getElementById('theme-toggle').addEventListener('click', toggleTheme);
    document.getElementById('lang-toggle').addEventListener('click', toggleLanguage);
});

function toggleTheme() {
    currentTheme = currentTheme === 'dark' ? 'light' : 'dark';
    applyTheme(currentTheme);
    localStorage.setItem('theme', currentTheme);
}

function applyTheme(theme) {
    document.documentElement.setAttribute('data-theme', theme);
    document.getElementById('theme-toggle').textContent = theme === 'dark' ? '☀️' : '🌙';
}

function toggleLanguage() {
    currentLang = currentLang === 'ru' ? 'en' : 'ru';
    applyLanguage(currentLang);
    localStorage.setItem('lang', currentLang);
}

function applyLanguage(lang) {
    const t = translations[lang];
    document.querySelectorAll('[data-i18n]').forEach(el => {
        const key = el.getAttribute('data-i18n');
        if (t[key]) el.innerHTML = t[key];
    });
    document.getElementById('lang-toggle').textContent = lang === 'ru' ? '🌐 EN' : '🌐 RU';
    document.documentElement.lang = lang;
}