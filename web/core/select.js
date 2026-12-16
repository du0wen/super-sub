import { esc } from './dom.js';
import { icon } from './icons.js';

const WRAPPER_CLASSES = ['w-full', 'w-36', 'w-52', 'w-56', 'w-60', 'w-64', 'shrink-0', 'flex-1', 'min-w-0'];
const TRIGGER_CLASSES = ['h-8', 'h-9', 'btn-secondary', 'input-base', 'font-medium', 'mono'];

let activeMenu = null;
let activeSelect = null;
let activeTrigger = null;
let focusedIdx = -1;

function closeMenu(refocus = false) {
    if (activeTrigger) {
        activeTrigger.setAttribute('aria-expanded', 'false');
    }
    if (activeMenu) {
        activeMenu.remove();
    }
    const prevTrigger = activeTrigger;
    activeMenu = null;
    activeSelect = null;
    activeTrigger = null;
    focusedIdx = -1;
    if (refocus && prevTrigger && prevTrigger.isConnected) {
        prevTrigger.focus();
    }
}

function positionMenu(menu, trigger) {
    const rect = trigger.getBoundingClientRect();
    const minWidth = Math.max(rect.width, 160);
    menu.style.minWidth = `${minWidth}px`;
    const maxW = Math.min(window.innerWidth - 16, Math.max(minWidth, 320));
    menu.style.maxWidth = `${maxW}px`;

    const menuWidth = Math.max(menu.offsetWidth, minWidth);
    const left = Math.max(8, Math.min(rect.left, window.innerWidth - menuWidth - 8));
    menu.style.left = `${left}px`;

    const spaceBelow = window.innerHeight - rect.bottom - 12;
    const spaceAbove = rect.top - 12;
    const estHeight = Math.min(menu.scrollHeight || 220, 260);
    if (spaceBelow >= estHeight || spaceBelow >= spaceAbove) {
        menu.style.top = `${rect.bottom + 6}px`;
        menu.style.bottom = '';
    }
    else {
        menu.style.top = '';
        menu.style.bottom = `${window.innerHeight - rect.top + 6}px`;
    }
}

function updateFocusVisual() {
    if (!activeMenu)
        return;
    const items = activeMenu.querySelectorAll('.ui-select-option');
    items.forEach((btn, i) => {
        if (i === focusedIdx) {
            btn.dataset.focused = 'true';
            btn.scrollIntoView({ block: 'nearest' });
        }
        else {
            delete btn.dataset.focused;
        }
    });
}

function openMenu(select, trigger) {
    if (activeSelect === select && activeMenu) {
        closeMenu(true);
        return;
    }
    closeMenu(false);

    const options = Array.from(select.options);
    const menu = document.createElement('div');
    menu.className = 'ui-select-menu';
    menu.setAttribute('role', 'listbox');

    const selectedIdx = select.selectedIndex;
    menu.innerHTML = options
        .map((opt, idx) => {
        const isSelected = idx === selectedIdx;
        const showCheck = isSelected && opt.value !== '';
        return `
      <button type="button" role="option" aria-selected="${isSelected ? 'true' : 'false'}"
        data-opt-idx="${idx}" data-selected="${isSelected ? 'true' : 'false'}"
        class="ui-select-option" ${opt.disabled ? 'disabled' : ''}>
        <span class="truncate">${esc(opt.textContent || '')}</span>
        ${showCheck ? `<span class="shrink-0" style="color: var(--accent-primary);">${icon('check', 'h-3.5 w-3.5')}</span>` : ''}
      </button>`;
    })
        .join('');

    document.body.appendChild(menu);
    activeMenu = menu;
    activeSelect = select;
    activeTrigger = trigger;
    focusedIdx = selectedIdx >= 0 ? selectedIdx : 0;

    trigger.setAttribute('aria-expanded', 'true');
    positionMenu(menu, trigger);
    updateFocusVisual();

    menu.querySelectorAll('[data-opt-idx]').forEach((btn) => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            const idx = Number(btn.dataset.optIdx);
            const opt = select.options[idx];
            if (!opt || opt.disabled)
                return;
            select.value = opt.value;
            closeMenu(true);
            select.dispatchEvent(new Event('change', { bubbles: true }));
        });
    });
}

function syncTrigger(select, trigger) {
    const labelEl = trigger.querySelector('[data-ui-label]');
    const opt = select.options[select.selectedIndex] || select.options[0];
    if (labelEl) {
        labelEl.textContent = opt ? opt.textContent || '' : '';
    }
    trigger.disabled = select.disabled;
}

export function enhanceSelect(select) {
    if (!select || select.dataset.uiSelectBound === '1' || select.multiple)
        return;
    select.dataset.uiSelectBound = '1';

    const wrapperCls = ['ui-select'];
    const triggerCls = ['ui-select-trigger', 'focus-ring'];
    for (const cls of WRAPPER_CLASSES) {
        if (select.classList.contains(cls))
            wrapperCls.push(cls);
    }
    for (const cls of TRIGGER_CLASSES) {
        if (select.classList.contains(cls))
            triggerCls.push(cls);
    }
    if (!select.classList.contains('btn-secondary') && !select.classList.contains('input-base')) {
        triggerCls.push('input-base');
    }
    if (!select.classList.contains('h-8') && !select.classList.contains('h-9')) {
        triggerCls.push('h-9');
    }

    select.classList.add('ui-select-native');
    select.tabIndex = -1;
    select.setAttribute('aria-hidden', 'true');

    const wrapper = document.createElement('div');
    wrapper.className = wrapperCls.join(' ');
    const trigger = document.createElement('button');
    trigger.type = 'button';
    trigger.className = triggerCls.join(' ');
    trigger.setAttribute('aria-haspopup', 'listbox');
    trigger.setAttribute('aria-expanded', 'false');
    if (select.style.borderColor) {
        trigger.style.borderColor = select.style.borderColor;
    }
    trigger.innerHTML = `<span class="truncate" data-ui-label></span><span class="ui-select-chevron shrink-0">${icon('chevronDown', 'h-3.5 w-3.5')}</span>`;
    wrapper.appendChild(trigger);
    select.insertAdjacentElement('afterend', wrapper);

    syncTrigger(select, trigger);

    trigger.addEventListener('click', (e) => {
        e.stopPropagation();
        if (select.disabled)
            return;
        openMenu(select, trigger);
    });
    select.addEventListener('change', () => syncTrigger(select, trigger));
}

export function enhanceSelectsIn(root = document) {
    root.querySelectorAll('select').forEach((sel) => enhanceSelect(sel));
}

let initialized = false;
export function initCustomSelects() {
    if (initialized)
        return;
    initialized = true;

    enhanceSelectsIn(document);

    window.addEventListener('click', (e) => {
        if (!activeMenu)
            return;
        if (activeMenu.contains(e.target) || activeTrigger?.contains(e.target))
            return;
        closeMenu(false);
    });

    window.addEventListener('resize', () => {
        if (activeMenu)
            closeMenu(false);
    });

    window.addEventListener('scroll', (e) => {
        if (!activeMenu)
            return;
        if (e.target === activeMenu || (e.target instanceof Node && activeMenu.contains(e.target)))
            return;
        closeMenu(false);
    }, true);

    window.addEventListener('keydown', (e) => {
        if (!activeMenu || !activeSelect)
            return;
        const opts = Array.from(activeMenu.querySelectorAll('.ui-select-option'));
        if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            closeMenu(true);
            return;
        }
        if (e.key === 'ArrowDown') {
            e.preventDefault();
            for (let step = 1; step <= opts.length; step++) {
                const next = (focusedIdx + step) % opts.length;
                if (!opts[next]?.disabled) {
                    focusedIdx = next;
                    updateFocusVisual();
                    break;
                }
            }
            return;
        }
        if (e.key === 'ArrowUp') {
            e.preventDefault();
            for (let step = 1; step <= opts.length; step++) {
                const next = (focusedIdx - step + opts.length) % opts.length;
                if (!opts[next]?.disabled) {
                    focusedIdx = next;
                    updateFocusVisual();
                    break;
                }
            }
            return;
        }
        if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            const target = opts[focusedIdx];
            if (target && !target.disabled)
                target.click();
        }
    }, true);

    const observer = new MutationObserver((mutations) => {
        if (activeSelect && !activeSelect.isConnected) {
            closeMenu(false);
        }
        for (const m of mutations) {
            for (const node of m.addedNodes) {
                if (!(node instanceof Element))
                    continue;
                if (node.tagName === 'SELECT')
                    enhanceSelect(node);
                else
                    enhanceSelectsIn(node);
            }
        }
    });
    observer.observe(document.body, { childList: true, subtree: true });
}
