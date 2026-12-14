// Состояние приложения
let printers = [];
let currentSort = { field: 'name', direction: 'asc' };
let currentTheme = 'dark';
let nameManual = false;
let modelManual = false;

// Инициализация при загрузке
document.addEventListener('DOMContentLoaded', async () => {
    await loadSettings();
    await loadPrinters();
    setupEventListeners();
    applyTheme(currentTheme);
});

// Загрузка настроек
async function loadSettings() {
    try {
        const settings = await window.go.main.App.GetSettings();
        currentTheme = settings.theme || 'light';
        document.getElementById('settings-community').value = settings.default_community || 'public';
        document.getElementById('settings-timeout').value = settings.default_timeout || 2;
        document.getElementById('settings-language').value = settings.language || 'ru';
        document.getElementById('settings-theme').value = currentTheme;
    } catch (err) {
        showToast('Ошибка загрузки настроек: ' + err, 'error');
    }
}

// Загрузка списка принтеров
async function loadPrinters() {
    try {
        printers = await window.go.main.App.GetPrinters();
        renderPrinters();
    } catch (err) {
        showToast('Ошибка загрузки принтеров: ' + err, 'error');
    }
}

// Рендер таблицы
function renderPrinters() {
    const tbody = document.getElementById('printers-body');
    const emptyState = document.getElementById('empty-state');
    const searchTerm = document.getElementById('search').value.toLowerCase();

    // Фильтрация
    let filtered = printers.filter(p =>
        (p.name || '').toLowerCase().includes(searchTerm) ||
        (p.ip || '').toLowerCase().includes(searchTerm) ||
        (p.model || '').toLowerCase().includes(searchTerm)
    );

    // Сортировка
    filtered.sort((a, b) => {
        let va = a[currentSort.field];
        let vb = b[currentSort.field];
        if (typeof va === 'string') {
            va = va.toLowerCase();
            vb = vb.toLowerCase();
        }
        if (va < vb) return currentSort.direction === 'asc' ? -1 : 1;
        if (va > vb) return currentSort.direction === 'asc' ? 1 : -1;
        return 0;
    });

    // Отображение
    if (filtered.length === 0) {
        tbody.innerHTML = '';
        emptyState.style.display = 'block';
        return;
    }

    emptyState.style.display = 'none';
    tbody.innerHTML = filtered.map((p, i) => {
        const rowClass = getRowClass(p);
        const st = getStatusInfo(p);
        const statusClass = st.cls;
        const statusText = st.text;
        // Форматируем последние 5 дельт
        let deltaText = '—';
        if (p.deltas && p.deltas.length > 0) {
            deltaText = p.deltas.map(d => d > 0 ? '+' + d : d).join(', ');
        }
        const statusMsg = p.status_msg ? '<br><small style="color:var(--text-muted)">' + escapeHtml(p.status_msg) + '</small>' : '';

        return `
            <tr class="${rowClass}">
                <td>${i + 1}</td>
                <td>${escapeHtml(p.name)}${p.comment ? ' <span class="comment-badge" title="' + escapeHtml(p.comment) + '">💬</span>' : ''}</td>
                <td>${p.ip}</td>
                <td>${escapeHtml(p.model)}</td>
                <td class="count">${formatNumber(p.page_count)}</td>
                <td class="delta">${deltaText}</td>
                <td><span class="status-badge ${statusClass}">${statusText}</span>${statusMsg}</td>
                <td>${p.last_poll || '—'}</td>
                <td>
                    <button class="btn btn-secondary btn-small" onclick="pollPrinter('${p.ip}')" title="Опросить">🔄</button>
                    <button class="btn btn-secondary btn-small" onclick="editPrinter('${p.ip}')" title="Редактировать">✏️</button>
                    <button class="btn btn-danger btn-small" onclick="deletePrinter('${p.ip}')" title="Удалить">🗑️</button>
                </td>
            </tr>
        `;
    }).join('');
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

// Опрос одного принтера
async function pollPrinter(ip) {
    try {
        showToast('Опрос принтера ' + ip + '...', 'info');
        const dto = await window.go.main.App.PollPrinter(ip);
        const idx = printers.findIndex(p => p.ip === ip);
        if (idx !== -1) printers[idx] = dto;
        renderPrinters();
        if (dto.status === 'ok') {
            showToast('✅ ' + ip + ': ' + formatNumber(dto.page_count) + ' стр.', 'success');
        } else {
            showToast('❌ ' + ip + ': ' + dto.status_msg, 'error');
        }
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    }
}

// Опрос всех
async function pollAll() {
    try {
        showToast('Опрос всех принтеров...', 'info');
        const results = await window.go.main.App.PollAll();
        printers = results;
        renderPrinters();
        const ok = results.filter(r => r.status === 'ok').length;
        const err = results.filter(r => r.status !== 'ok').length;
        const msg = `Опрос завершён: ${ok} OK, ${err} ошибок`;
        showToast(msg, err > 0 ? 'error' : 'success');
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    }
}

// Добавление принтера
function openAddPrinter() {
    document.getElementById('modal-printer-title').textContent = 'Добавить принтер';
    document.getElementById('printer-old-ip').value = '';
    document.getElementById('printer-ip').value = '';
    document.getElementById('printer-ip').disabled = false;
    document.getElementById('printer-name').value = '';
    document.getElementById('printer-model').value = '';
    document.getElementById('printer-community').value = document.getElementById('settings-community').value || 'public';
    document.getElementById('printer-timeout').value = document.getElementById('settings-timeout').value || 2;
    document.getElementById('printer-threshold-warning').value = 50000;
    document.getElementById('printer-threshold-critical').value = 100000;
    syncThresholdsState(false);
    document.getElementById('thresholds-group').style.display = 'none';
    // Сброс состояния кнопки lookup
    document.getElementById('btn-lookup').disabled = false;
    document.getElementById('btn-lookup').textContent = '🔍';
    openModal('modal-printer');
    document.getElementById('printer-comment').value = '';
    nameManual = false;
    modelManual = false;
}

// Редактирование принтера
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
    document.getElementById('printer-thresholds-enabled').checked = p.thresholds_enabled || false;
    document.getElementById('printer-threshold-warning').value = p.warning || 50000;
    document.getElementById('printer-threshold-critical').value = p.critical || 100000;
    document.getElementById('printer-threshold-warning').value = p.warning || 50000;
    document.getElementById('printer-threshold-critical').value = p.critical || 100000;
    syncThresholdsState(p.thresholds_enabled || false);
    openModal('modal-printer');
    document.getElementById('printer-comment').value = p.comment || '';
    nameManual = p.name_manual || false;
    modelManual = p.model_manual || false;
}

// Удаление принтера
async function deletePrinter(ip) {
    if (!confirm('Вы уверены, что хотите удалить принтер ' + ip + '?')) return;
    try {
        await window.go.main.App.RemovePrinter(ip);
        printers = printers.filter(p => p.ip !== ip);
        renderPrinters();
        showToast('Принтер удалён', 'success');
    } catch (err) {
        showToast('Ошибка удаления: ' + err, 'error');
    }
}

// Синхронизация состояния блока порогов с чекбоксом
function syncThresholdsState(enabled) {
    const group = document.getElementById('thresholds-group');
    const warningInput = document.getElementById('printer-threshold-warning');
    const criticalInput = document.getElementById('printer-threshold-critical');
    const checkbox = document.getElementById('printer-thresholds-enabled');

    checkbox.checked = enabled;
    if (enabled) {
        group.classList.remove('locked');
        warningInput.disabled = false;
        criticalInput.disabled = false;
    } else {
        group.classList.add('locked');
        warningInput.disabled = true;
        criticalInput.disabled = true;
    }
}

// Сохранение принтера
async function savePrinter() {
    const form = document.getElementById('form-printer');
    if (!form.checkValidity()) {
        form.reportValidity();
        return;
    }

    const oldIP = document.getElementById('printer-old-ip').value;
    const ip = document.getElementById('printer-ip').value;
    const name = document.getElementById('printer-name').value;
    const model = document.getElementById('printer-model').value;
    const community = document.getElementById('printer-community').value || 'public';
    const timeout = parseInt(document.getElementById('printer-timeout').value) || 2;
    const thresholdsEnabled = document.getElementById('printer-thresholds-enabled').checked;
    const warning = parseInt(document.getElementById('printer-threshold-warning').value) || 50000;
    const critical = parseInt(document.getElementById('printer-threshold-critical').value) || 100000;

    try {
        const payload = {
            ip, name, model, community, timeout,
            name_manual: nameManual,
            model_manual: modelManual,
            comment: document.getElementById('printer-comment').value.trim(),
            thresholds_enabled: thresholdsEnabled,
            warning, critical
        };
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

// Сохранение настроек
async function saveSettings() {
    const settings = {
        default_community: document.getElementById('settings-community').value || 'public',
        default_timeout: parseInt(document.getElementById('settings-timeout').value) || 2,
        language: document.getElementById('settings-language').value,
        theme: document.getElementById('settings-theme').value,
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

// Экспорт HTML
async function exportHTML() {
    try {
        const path = await window.go.main.App.ExportHTML();
        if (!path) return; // пользователь отменил диалог
        const fileName = path.split(/[\\/]/).pop();
        showToast('Отчёт сохранён: ' + fileName, 'success');
    } catch (err) {
        showToast('Ошибка экспорта: ' + err, 'error');
    }
}

// Тема
function applyTheme(theme) {
    document.documentElement.setAttribute('data-theme', theme);
    document.getElementById('btn-theme').textContent = theme === 'dark' ? '☀️' : '🌙';
}

async function toggleTheme() {
    currentTheme = currentTheme === 'light' ? 'dark' : 'light';
    applyTheme(currentTheme);
    try {
        await window.go.main.App.SetTheme(currentTheme);
    } catch (err) {
        console.error(err);
    }
}

// Модальные окна
function openModal(id) {
    document.getElementById(id).style.display = 'flex';
}

function closeModal(id) {
    document.getElementById(id).style.display = 'none';
}

// Toast уведомления
function showToast(message, type = 'info') {
    const container = document.getElementById('toast-container');
    const toast = document.createElement('div');
    toast.className = `toast toast-${type}`;
    toast.textContent = message;
    container.appendChild(toast);
    setTimeout(() => toast.remove(), 4000);
}

// Автозаполнение по SNMP
async function lookupPrinter() {
    const ip = document.getElementById('printer-ip').value;
    const community = document.getElementById('printer-community').value || 'public';
    const timeout = parseInt(document.getElementById('printer-timeout').value) || 2;

    if (!ip) {
        showToast('Сначала введите IP-адрес', 'error');
        return;
    }

    const btn = document.getElementById('btn-lookup');
    btn.disabled = true;
    btn.textContent = '⏳';
    showToast('Поиск принтера...', 'info');

    try {
        const result = await window.go.main.App.LookupPrinter(ip, community, timeout);
        if (result.error) {
            showToast('Ошибка: ' + result.error, 'error');
        } else {
            // Заполняем поля, если они пустые
            const nameField = document.getElementById('printer-name');
            const modelField = document.getElementById('printer-model');
            if (!nameField.value) nameField.value = result.name || '';
            if (!modelField.value) modelField.value = result.model || '';
            showToast(`Найден: ${result.name} (${result.model}) — ${result.page_count.toLocaleString('ru-RU')} стр.`, 'success');
            nameManual = false;
            modelManual = false;
        }
    } catch (err) {
        showToast('Ошибка: ' + err, 'error');
    } finally {
        btn.disabled = false;
        btn.textContent = '🔍';
    }
}

// Event listeners
function setupEventListeners() {
    document.getElementById('btn-add').addEventListener('click', openAddPrinter);
    document.getElementById('btn-refresh-all').addEventListener('click', pollAll);
    document.getElementById('btn-export').addEventListener('click', exportHTML);
    document.getElementById('btn-settings').addEventListener('click', () => openModal('modal-settings'));
    document.getElementById('btn-theme').addEventListener('click', toggleTheme);

    document.getElementById('btn-save-printer').addEventListener('click', savePrinter);
    document.getElementById('btn-save-settings').addEventListener('click', saveSettings);

    document.getElementById('btn-copy').addEventListener('click', copyTable);

    document.querySelectorAll('[data-close]').forEach(btn => {
        btn.addEventListener('click', () => closeModal(btn.dataset.close));
    });

    document.querySelectorAll('.modal').forEach(modal => {
        modal.addEventListener('click', (e) => {
            if (e.target === modal) closeModal(modal.id);
        });
    });

    document.getElementById('search').addEventListener('input', renderPrinters);

    document.querySelectorAll('th[data-sort]').forEach(th => {
        th.addEventListener('click', () => {
            const field = th.dataset.sort;
            if (currentSort.field === field) {
                currentSort.direction = currentSort.direction === 'asc' ? 'desc' : 'asc';
            } else {
                currentSort.field = field;
                currentSort.direction = 'asc';
            }
            renderPrinters();
        });
    });

    document.getElementById('printer-thresholds-enabled').addEventListener('change', (e) => {
        syncThresholdsState(e.target.checked);
    });

    // Горячие клавиши
    document.addEventListener('keydown', (e) => {
        if (e.ctrlKey && e.key === 'n') {
            e.preventDefault();
            openAddPrinter();
        }
        if (e.ctrlKey && e.key === 'r') {
            e.preventDefault();
            pollAll();
        }
        if (e.ctrlKey && e.key === 'e') {
            e.preventDefault();
            exportHTML();
        }
        if (e.key === 'Escape') {
            document.querySelectorAll('.modal').forEach(m => closeModal(m.id));
        }
        if (e.ctrlKey && e.key === 'c' && !e.target.matches('input, textarea')) {
            e.preventDefault();
            copyTable();
        }
    });
    document.getElementById('btn-lookup').addEventListener('click', lookupPrinter);

    document.getElementById('printer-name').addEventListener('input', () => {
        nameManual = document.getElementById('printer-name').value.trim() !== '';
    });
    document.getElementById('printer-model').addEventListener('input', () => {
        modelManual = document.getElementById('printer-model').value.trim() !== '';
    });
}

// Маппинг статуса в класс и текст бейджа
function getStatusInfo(p) {
    switch (p.status) {
        case 'ok': return { cls: 'status-ok', text: 'OK' };
        case 'error': return { cls: 'status-error', text: 'Ошибка' };
        case 'pending':
        default: return { cls: 'status-pending', text: 'Требует обновления' };
    }
}

// Копирование таблицы в буфер обмена (TSV формат для Excel)
async function copyTable() {
    if (printers.length === 0) {
        showToast('Нет данных для копирования', 'error');
        return;
    }

    const headers = ['#', 'Имя', 'IP', 'Модель', 'Счётчик', 'Дельта', 'Статус', 'Комментарий', 'Последний опрос'];
    const rows = printers.map((p, i) => [
        (i + 1).toString(),
        p.name || '',
        p.ip,
        p.model || '',
        p.page_count.toString(),
        (p.deltas && p.deltas.length > 0) ? p.deltas.map(d => d > 0 ? '+' + d : d).join(', ') : '',
        getStatusInfo(p).text,
        p.comment || '',
        p.last_poll || ''
    ]);

    const tsv = [headers.join('\t'), ...rows.map(r => r.join('\t'))].join('\n');

    try {
        await navigator.clipboard.writeText(tsv);
        showToast('Таблица скопирована в буфер обмена', 'success');
    } catch (err) {
        showToast('Ошибка копирования: ' + err, 'error');
    }
}

// Делаем функции доступными из HTML (для onclick)
window.pollPrinter = pollPrinter;
window.editPrinter = editPrinter;
window.deletePrinter = deletePrinter;
window.lookupPrinter = lookupPrinter;