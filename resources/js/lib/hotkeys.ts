export const isMac =
    navigator.platform.startsWith('Mac') ||
    (navigator as Navigator & { userAgentData?: { platform?: string } }).userAgentData?.platform === 'macOS';

export type Hotkey =
    | { action: 'palette' | 'unfocus' | 'maximize' | 'fullscreen' | 'broadcast' }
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
    if (e.code === 'KeyX' && (isMac ? !shift : true)) return { action: 'unfocus' };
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
          unfocus: '⌘X',
          fullscreen: '⌘⇧↵',
          broadcast: '⌘⇧B',
          focus: '⌘1–9',
          nudge: '⌥←/→',
          close: '⌫',
          tileAria: 'Meta+Enter Alt+ArrowLeft Alt+ArrowRight Backspace',
      }
    : {
          palette: 'Ctrl+Shift+K',
          maximize: 'Ctrl+Shift+Enter',
          unfocus: 'Ctrl+Shift+X',
          fullscreen: 'F11',
          broadcast: 'Ctrl+Shift+B',
          focus: 'Ctrl+Shift+1–9',
          nudge: 'Alt+←/→',
          close: 'Delete',
          tileAria: 'Control+Shift+Enter Alt+ArrowLeft Alt+ArrowRight Delete',
      };
