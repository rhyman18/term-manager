export const isMac =
    navigator.platform.startsWith('Mac') ||
    (navigator as Navigator & { userAgentData?: { platform?: string } }).userAgentData?.platform === 'macOS';

export type Hotkey =
    | { action: 'palette' | 'close' | 'maximize' | 'fullscreen' | 'broadcast' }
    | { action: 'tab'; step: 1 | -1 }
    | { action: 'focus'; n: number };

export function hotkey(e: KeyboardEvent): Hotkey | null {
    if (e.type !== 'keydown' && e.type !== 'keypress' && e.type !== 'keyup') {
        return null;
    }
    if (!isMac && e.key === 'F11' && !e.ctrlKey && !e.altKey && !e.metaKey && !e.shiftKey) {
        return { action: 'fullscreen' };
    }

    const mod = isMac ? e.metaKey && !e.ctrlKey && !e.altKey : e.ctrlKey && e.shiftKey && !e.metaKey && !e.altKey;
    if (!mod) {
        return null;
    }
    const shift = e.shiftKey;
    const digit = /^Digit([1-9])$/.exec(e.code);

    if (e.code === 'KeyK' && (isMac ? !shift : true)) return { action: 'palette' };
    if (digit && (isMac ? !shift : true)) return { action: 'focus', n: Number(digit[1]) };
    if (e.code === 'KeyX' && (isMac ? !shift : true)) return { action: 'close' };
    if ((isMac ? shift : true) && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
        return { action: 'tab', step: e.key === 'ArrowRight' ? 1 : -1 };
    }
    if (e.key === 'Enter') return { action: isMac && shift ? 'fullscreen' : 'maximize' };
    if (e.code === 'KeyB' && (isMac ? shift : true)) return { action: 'broadcast' };

    return null;
}

export const keys = isMac
    ? {
          palette: '⌘K',
          maximize: '⌘↵',
          fullscreen: '⌘⇧↵',
          broadcast: '⌘⇧B',
          focus: '⌘1–9',
          nudge: '⌥←/→',
          close: '⌘X',
          tileAria: 'Meta+Enter Alt+ArrowLeft Alt+ArrowRight Meta+X',
      }
    : {
          palette: 'Ctrl+Shift+K',
          maximize: 'Ctrl+Shift+Enter',
          fullscreen: 'F11',
          broadcast: 'Ctrl+Shift+B',
          focus: 'Ctrl+Shift+1–9',
          nudge: 'Alt+←/→',
          close: 'Ctrl+Shift+X',
          tileAria: 'Control+Shift+Enter Alt+ArrowLeft Alt+ArrowRight Control+Shift+X',
      };

// NOTE: Esc belongs to vim, less and shell shortcuts, so it leaves typing at once only at an idle prompt; while a
// program runs, the first Esc reaches it and a second one within 400 ms leaves. A maximized tile always gives Esc to the
// program; ⌘↵ goes back to the wall there.
export function escLeaves(idle: boolean, sinceLast: number): boolean {
    return idle || sinceLast < 400;
}
