// Состояние приложения
let printers = [];
let timeline = { dates: [], cells: {} };
let currentSort = { field: 'name', direction: 'asc' };
let currentTheme = 'dark';
let nameManual = false;
let modelManual = false;

document.addEventListener('DOMContentLoaded', async () => {
    await loadSettings();
    await loadPrinters();
    setupEventListeners();
    applyTheme(currentTheme);
});

// ==================== ЗАГРУЗКА ДАННЫХ ====================

async function loadSettings() {
    try {
        const settings = await window.go.main.App.GetSettings();
        currentTheme = settings.theme || 'dark';
        document.getElementById('settings-community').value = settings.default_community || 'public';
        document.getElementById('settings-timeout').value = settings.default_timeout || 2;
        document.getElementById('settings-language').value = settings.language || 'ru';
        document.getElementById('settings-theme').value = currentTheme;
    } catch (err) {
        showToast('Ошибка загрузки настроек: ' + err, 'error');
    }
}

async function loadPrinters() {
    try {
        printers = await window.go.main.App.GetPrinters();
        await loadTimeline();
        renderTable();
    } catch (err) {
        showToast('Ошибка загрузки принтеров: ' + err, 'error');
    }
}

async function loadTimeline() {
    try {
        timeline = await window.go.main.App.GetTimeline();
        if (!timeline || !timeline.dates) timeline = { dates: [], cells: {} };
        if (!timeline.cells) timeline.cells = {};
    } catch (err) {
        timeline = { dates: [], cells: {} };
    }
}

// ==================== РЕНДЕР ====================

function renderTable() {
    renderHead();
    renderBody();
}

function renderHead() {
    const head = document.getElementById('printers-head');
    let html = '<tr><th>#</th>';
    html += '<th data-sort="name">Имя</th>';
    html += '<th data-sort="ip">IP</th>';
    html += '<th data-sort="model">Модель</th>';
    html += '<th data-sort="page_count">Счётчик</th>';
    if (timeline.dates.length === 0) {
        html += '<th class="th-date">—</th>';
    } else {
        for (const d of timeline.dates) {
            html += '<th class="th-date">' + escapeHtml(d) + '</th>';
        }
    }
    html += '<th>Статус</th><th>Последний опрос</th><th>Действия</th></tr>';
    head.innerHTML = html;
}

function renderBody() {
    const tbody = document.getElementById('printers-body');
    const emptyState = document.getElementById('empty-state');
    const searchTerm = document.getElementById('search').value.toLowerCase();

    let filtered = printers.filter(p =>
        (p.name || '').toLowerCase().includes(searchTerm) ||
        (p.ip || '').toLowerCase().includes(searchTerm) ||
        (p.model || '').toLowerCase().includes(searchTerm)
    );

    filtered.sort((a, b) => {
        let va = a[currentSort.field];
        let vb = b[currentSort.field];
        if (typeof va === 'string') { va = va.toLowerCase(); vb = (vb || '').toLowerCase(); }
        if (va < vb) return currentSort.direction === 'asc' ? -1 : 1;
        if (va > vb) return currentSort.direction === 'asc' ? 1 : -1;
        return 0;
    });

    if (filtered.length === 0) {
        tbody.innerHTML = '';
        emptyState.style.display = 'block';
        return;
    }
    emptyState.style.display = 'none';

    tbody.innerHTML = filtered.map((p, i) => {
        const st = getStatusInfo(p);
        const statusMsg = p.status_msg ? '<br><small style="color:var(--text-muted)">' + escapeHtml(p.status_msg) + '</small>' : '';
        const commentBadge = p.comment ? ' <span class="comment-badge" title="' + escapeHtml(p.comment) + '">💬</span>' : '';

        let dateCells = '';
        if (timeline.dates.length === 0) {
            dateCells = '<td class="cell-empty">—</td>';
        } else {
            const cells = timeline.cells[p.ip] || [];
            dateCells = cells.map(cellHTML).join('');
        }

        return `
            <tr class="${getRowClass(p)}">
                <td>${i + 1}</td>
                <td>${escapeHtml(p.name)}${commentBadge}</td>
                <td>${p.ip}</td>
                <td>${escapeHtml(p.model)}</td>
                <td class="count">${formatNumber(p.page_count)}</td>
                ${dateCells}
                <td><span class="status-badge ${st.cls}">${st.text}</span>${statusMsg}</td>
                <td>${p.last_poll || '—'}</td>
                <td>
                    <button class="btn btn-secondary btn-small" onclick="pollPrinter('${p.ip}')" title="Опросить">🔄</button>
                    <button class="btn btn-secondary btn-small" onclick="editPrinter('${p.ip}')" title="Редактировать">✏️</button>
                    <button class="btn btn-danger btn-small" onclick="deletePrinter('${p.ip}')" title="Удалить">🗑️</button>
                </td>
            </tr>`;
    }).join('');
}

function cellHTML(c) {
    if (!c || !c.has_value) return '<td class="cell-empty">—</td>';
    let s = '<td class="cell-value">' + formatNumber(c.value);
    if (c.has_delta) {
        let cls = 'delta-zero', txt = '0';
        if (c.delta > 0) { cls = 'delta-pos'; txt = '+' + c.delta; }
        else if (c.delta < 0) { cls = 'delta-neg'; txt = String(c.delta); }
        s += ' <span class="' + cls + '">(' + txt + ')</span>';
    }
    return s + '</td>';
}

function cellText(c) {
    if (!c || !c.has_value) return '—';
    let s = String(c.value);
    if (c.has_delta) s += ' (' + (c.delta > 0 ? '+' + c.delta : c.delta) + ')';
    return s;
}

function getStatusInfo(p) {
    switch (p.status) {
        case 'ok': return { cls: 'status-ok', text: 'OK' };
        case 'error': return { cls: 'status-error', text: 'Ошибка' };
        default: return { cls: 'status-pending', text: 'Требует обновления' };
    }
}

function getRowClass(p) {
    if (!p.thresholds_enabled) return '';
    if (p.page_count >= p.critical) return 'row-critical';
    if (p.page_count >= p.warning) return 'row-warning';
    return '';
}

function formatNumber(n) {
    if (n === 0) return '0';
    return n.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ');
}

function escapeHtml(s) {
    if (!s) return '';
    return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

// ==================== ОПРОС ====================

async function pollPrinter(ip) {
    try {
        showToast('Опрос принтера ' + ip + '...', 'info');
        const dto = await window.go.main.App.PollPrinter(ip);
        const idx = printers.findIndex(p => p.ip === ip);
        if (idx !== -1) printers[idx] = dto;
        await loadTimeline();
        renderTable();
        if (dto.status === 'ok') {
            showToast('✅ ' + ip + ': ' + formatNumber(dto.page_count) + ' стр.', 'success');
        } else {
            showToast('❌ ' + ip + ': ' + dto.status_msg, 'error');
        }
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    }
}

async function pollAll() {
    try {
        showToast('Опрос всех принтеров...', 'info');
        const results = await window.go.main.App.PollAll();
        printers = results;
        await loadTimeline();
        renderTable();
        const ok = results.filter(r => r.status === 'ok').length;
        const bad = results.filter(r => r.status !== 'ok').length;
        showToast(`Опрос завершён: ${ok} OK, ${bad} ошибок`, bad > 0 ? 'error' : 'success');
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    }
}

// ==================== ФОРМА ПРИНТЕРА ====================

function syncThresholdsState(enabled) {
    const group = document.getElementById('thresholds-group');
    const w = document.getElementById('printer-threshold-warning');
    const c = document.getElementById('printer-threshold-critical');
    document.getElementById('printer-thresholds-enabled').checked = enabled;
    group.classList.toggle('locked', !enabled);
    w.disabled = !enabled;
    c.disabled = !enabled;
}

function openAddPrinter() {
    document.getElementById('modal-printer-title').textContent = 'Добавить принтер';
    document.getElementById('printer-old-ip').value = '';
    document.getElementById('printer-ip').value = '';
    document.getElementById('printer-ip').disabled = false;
    document.getElementById('printer-name').value = '';
    document.getElementById('printer-model').value = '';
    document.getElementById('printer-community').value = document.getElementById('settings-community').value || 'public';
    document.getElementById('printer-timeout').value = document.getElementById('settings-timeout').value || 2;
    document.getElementById('printer-comment').value = '';
    document.getElementById('printer-threshold-warning').value = 50000;
    document.getElementById('printer-threshold-critical').value = 100000;
    nameManual = false;
    modelManual = false;
    syncThresholdsState(false);
    const btn = document.getElementById('btn-lookup');
    btn.disabled = false;
    btn.textContent = '🔍';
    openModal('modal-printer');
}

function editPrinter(ip) {
    const p = printers.find(pr => pr.ip === ip);
    if (!p) return;
    document.getElementById('modal-printer-title').textContent = 'Редактировать принтер';
    document.getElementById('printer-old-ip').value = p.ip;
    document.getElementById('printer-ip').value = p.ip;
    document.getElementById('printer-ip').disabled = true;
    document.getElementById('printer-name').value = p.name || '';
    document.getElementById('printer-model').value = p.model || '';
    document.getElementById('printer-community').value = p.community || 'public';
    document.getElementById('printer-timeout').value = p.timeout || 2;
    document.getElementById('printer-comment').value = p.comment || '';
    document.getElementById('printer-threshold-warning').value = p.warning || 50000;
    document.getElementById('printer-threshold-critical').value = p.critical || 100000;
    nameManual = p.name_manual || false;
    modelManual = p.model_manual || false;
    syncThresholdsState(p.thresholds_enabled || false);
    openModal('modal-printer');
}

async function lookupPrinter() {
    const ip = document.getElementById('printer-ip').value;
    const community = document.getElementById('printer-community').value || 'public';
    const timeout = parseInt(document.getElementById('printer-timeout').value) || 2;
    if (!ip) { showToast('Сначала введите IP-адрес', 'error'); return; }

    const btn = document.getElementById('btn-lookup');
    btn.disabled = true;
    btn.textContent = '⏳';
    showToast('Поиск принтера...', 'info');
    try {
        const result = await window.go.main.App.LookupPrinter(ip, community, timeout);
        if (result.error) {
            showToast('Ошибка: ' + result.error, 'error');
        } else {
            const nameField = document.getElementById('printer-name');
            const modelField = document.getElementById('printer-model');
            if (!nameField.value) nameField.value = result.name || '';
            if (!modelField.value) modelField.value = result.model || '';
            nameManual = false;
            modelManual = false;
            showToast(`Найден: ${result.name} (${result.model}) — ${formatNumber(result.page_count)} стр.`, 'success');
        }
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    } finally {
        btn.disabled = false;
        btn.textContent = '🔍';
    }
}

async function savePrinter() {
    const form = document.getElementById('form-printer');
    if (!form.checkValidity()) { form.reportValidity(); return; }

    const oldIP = document.getElementById('printer-old-ip').value;
    const payload = {
        ip: document.getElementById('printer-ip').value,
        name: document.getElementById('printer-name').value,
        model: document.getElementById('printer-model').value,
        name_manual: nameManual,
        model_manual: modelManual,
        comment: document.getElementById('printer-comment').value.trim(),
        community: document.getElementById('printer-community').value || 'public',
        timeout: parseInt(document.getElementById('printer-timeout').value) || 2,
        thresholds_enabled: document.getElementById('printer-thresholds-enabled').checked,
        warning: parseInt(document.getElementById('printer-threshold-warning').value) || 50000,
        critical: parseInt(document.getElementById('printer-threshold-critical').value) || 100000
    };

    try {
        if (oldIP) {
            await window.go.main.App.UpdatePrinter(oldIP, payload);
            showToast('Принтер обновлён', 'success');
        } else {
            await window.go.main.App.AddPrinter(payload);
            showToast('Принтер добавлен', 'success');
        }
        closeModal('modal-printer');
        await loadPrinters();
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    }
}

async function deletePrinter(ip) {
    const confirmed = await window.go.main.App.ConfirmDialog(
        'Удалить принтер?',
        `Вы уверены, что хотите удалить принтер ${ip}?\n\nИстория счётчика будет потеряна.`
    );
    if (!confirmed) return;
    try {
        await window.go.main.App.RemovePrinter(ip);
        printers = printers.filter(p => p.ip !== ip);
        await loadTimeline();
        renderTable();
        showToast('Принтер удалён', 'success');
    } catch (err) {
        showToast('Ошибка удаления: ' + err, 'error');
    }
}

// ==================== НАСТРОЙКИ / ЭКСПОРТ ====================

async function saveSettings() {
    const settings = {
        default_community: document.getElementById('settings-community').value || 'public',
        default_timeout: parseInt(document.getElementById('settings-timeout').value) || 2,
        language: document.getElementById('settings-language').value,
        theme: document.getElementById('settings-theme').value
    };
    try {
        await window.go.main.App.UpdateSettings(settings);
        currentTheme = settings.theme;
        applyTheme(currentTheme);
        closeModal('modal-settings');
        showToast('Настройки сохранены', 'success');
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    }
}

async function exportHTML() {
    try {
        const path = await window.go.main.App.ExportHTML();
        if (!path) return;
        showToast('Отчёт сохранён: ' + path.split(/[\\/]/).pop(), 'success');
    } catch (err) {
        showToast('Ошибка экспорта: ' + err, 'error');
    }
}

async function exportConfig() {
    try {
        const path = await window.go.main.App.ExportConfig();
        if (!path) return;
        showToast('Конфиг экспортирован: ' + path.split(/[\\/]/).pop(), 'success');
    } catch (err) {
        showToast('Ошибка экспорта: ' + err, 'error');
    }
}

async function importConfig() {
    const confirmed = await window.go.main.App.ConfirmDialog(
        'Импорт конфигурации',
        'Текущий список принтеров будет заменён импортированным. Продолжить?'
    );
    if (!confirmed) return;
    try {
        await window.go.main.App.ImportConfig();
        await loadSettings();
        await loadPrinters();
        applyTheme(currentTheme);
        showToast('Конфиг импортирован', 'success');
    } catch (err) {
        showToast('Ошибка импорта: ' + err, 'error');
    }
}

async function copyTable() {
    if (printers.length === 0) { showToast('Нет данных для копирования', 'error'); return; }

    const headers = ['#', 'Имя', 'IP', 'Модель', 'Счётчик', ...timeline.dates, 'Статус', 'Комментарий', 'Последний опрос'];
    const rows = printers.map((p, i) => {
        const cells = timeline.dates.length === 0
            ? ['—']
            : (timeline.cells[p.ip] || []).map(cellText);
        return [
            (i + 1).toString(),
            p.name || '',
            p.ip,
            p.model || '',
            p.page_count.toString(),
            ...cells,
            getStatusInfo(p).text,
            p.comment || '',
            p.last_poll || ''
        ];
    });

    const tsv = [headers.join('\t'), ...rows.map(r => r.join('\t'))].join('\n');
    try {
        await navigator.clipboard.writeText(tsv);
        showToast('Таблица скопирована в буфер обмена', 'success');
    } catch (err) {
        showToast('Ошибка копирования: ' + err, 'error');
    }
}

// ==================== ТЕМЫ / МОДАЛКИ / TOAST ====================

function applyTheme(theme) {
    document.documentElement.setAttribute('data-theme', theme);
    document.getElementById('btn-theme').textContent = theme === 'dark' ? '☀️' : '🌙';
}

async function toggleTheme() {
    currentTheme = currentTheme === 'light' ? 'dark' : 'light';
    applyTheme(currentTheme);
    try { await window.go.main.App.SetTheme(currentTheme); } catch (err) { console.error(err); }
}

function openModal(id) { document.getElementById(id).style.display = 'flex'; }
function closeModal(id) { document.getElementById(id).style.display = 'none'; }

function showToast(message, type = 'info') {
    const container = document.getElementById('toast-container');
    const toast = document.createElement('div');
    toast.className = `toast toast-${type}`;
    toast.textContent = message;
    container.appendChild(toast);
    setTimeout(() => toast.remove(), 4000);
}

// ==================== СОБЫТИЯ ====================

function setupEventListeners() {
    document.getElementById('btn-add').addEventListener('click', openAddPrinter);
    document.getElementById('btn-refresh-all').addEventListener('click', pollAll);
    document.getElementById('btn-export').addEventListener('click', exportHTML);
    document.getElementById('btn-copy').addEventListener('click', copyTable);
    document.getElementById('btn-export-config').addEventListener('click', exportConfig);
    document.getElementById('btn-import-config').addEventListener('click', importConfig);
    document.getElementById('btn-settings').addEventListener('click', () => openModal('modal-settings'));
    document.getElementById('btn-theme').addEventListener('click', toggleTheme);
    document.getElementById('btn-save-printer').addEventListener('click', savePrinter);
    document.getElementById('btn-save-settings').addEventListener('click', saveSettings);
    document.getElementById('btn-lookup').addEventListener('click', lookupPrinter);

    // Сортировка через делегирование (thead перерисовывается)
    document.getElementById('printers-head').addEventListener('click', (e) => {
        const th = e.target.closest('th[data-sort]');
        if (!th) return;
        const field = th.dataset.sort;
        if (currentSort.field === field) {
            currentSort.direction = currentSort.direction === 'asc' ? 'desc' : 'asc';
        } else {
            currentSort.field = field;
            currentSort.direction = 'asc';
        }
        renderTable();
    });

    document.querySelectorAll('[data-close]').forEach(btn => {
        btn.addEventListener('click', () => closeModal(btn.dataset.close));
    });
    document.querySelectorAll('.modal').forEach(modal => {
        modal.addEventListener('click', (e) => { if (e.target === modal) closeModal(modal.id); });
    });

    document.getElementById('search').addEventListener('input', renderTable);

    document.getElementById('printer-thresholds-enabled').addEventListener('change', (e) => {
        syncThresholdsState(e.target.checked);
    });
    document.getElementById('printer-name').addEventListener('input', () => {
        nameManual = document.getElementById('printer-name').value.trim() !== '';
    });
    document.getElementById('printer-model').addEventListener('input', () => {
        modelManual = document.getElementById('printer-model').value.trim() !== '';
    });

    document.addEventListener('keydown', (e) => {
        if (e.ctrlKey && e.key === 'n') { e.preventDefault(); openAddPrinter(); }
        if (e.ctrlKey && e.key === 'r') { e.preventDefault(); pollAll(); }
        if (e.ctrlKey && e.key === 'e') { e.preventDefault(); exportHTML(); }
        if (e.ctrlKey && e.key === 'c' && !e.target.matches('input, textarea')) { e.preventDefault(); copyTable(); }
        if (e.key === 'Escape') document.querySelectorAll('.modal').forEach(m => closeModal(m.id));
    });
}

window.pollPrinter = pollPrinter;
window.editPrinter = editPrinter;
window.deletePrinter = deletePrinter;