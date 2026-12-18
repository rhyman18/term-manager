import { markRaw, onBeforeUnmount, onMounted, reactive, ref, watch, type Ref } from 'vue';
import { Terminal } from '@xterm/xterm';
import { FitAddon } from '@xterm/addon-fit';
import { Unicode11Addon } from '@xterm/addon-unicode11';
import { WebLinksAddon } from '@xterm/addon-web-links';
import '@xterm/xterm/css/xterm.css';
import { escLeaves, hotkey, isMac } from '../lib/hotkeys';
import { defaultSize, fontFamily, fontSize, fontsReady, theme } from '../lib/theme';
import { notify, refreshSessions, runtime, toNavigate, wall, type Flag } from './useWall';
import { shellMark, type Marks } from '../lib/status';
import type { Session } from '../types';

export interface Connection {
    term: Terminal;
    send(data: string): boolean;
}

export const connections = new Map<string, Connection>();

const encoder = new TextEncoder();
// eslint-disable-next-line no-control-regex
const ansi = /\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[()][0-9A-Za-z]/g;
const rank: Record<Flag, number> = { unread: 1, done: 2, alert: 3, fail: 4 };

export function useTerminal(
    session: () => Session,
    host: Ref<HTMLElement | null>,
    sfMono: boolean,
    keywords: () => string[],
) {
    const id = session().id;
    const state = runtime(id);
    const natural = reactive({ w: 0, h: 0 });
    const opened = ref(false);
    const term = markRaw(
        new Terminal({
            ...defaultSize,
            fontFamily,
            fontSize,
            theme,
            scrollback: 5000,
            allowProposedApi: true,
            cursorBlink: false,
            cursorInactiveStyle: 'outline',
            macOptionClickForcesSelection: true,
        }),
    );
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.loadAddon(new Unicode11Addon());
    term.loadAddon(new WebLinksAddon());
    term.unicode.activeVersion = '11';

    // NOTE: the server answers DA1 itself, so xterm's own reply would reach the shell twice.
    term.parser.registerCsiHandler({ final: 'c' }, () => true);
    let escAt = 0;
    term.attachCustomKeyEventHandler((e) => {
        if (hotkey(e)) return false;
        if (
            e.type === 'keydown' &&
            e.key === 'Escape' &&
            !wall.maxed &&
            !e.repeat &&
            !e.isComposing &&
            !e.altKey &&
            !e.ctrlKey &&
            !e.metaKey &&
            !e.shiftKey
        ) {
            const now = Date.now();
            // NOTE: fzf (Ctrl+R, fzf-tab) draws on the normal screen while the prompt is still idle; it turns on mouse
            // reporting, which a bare prompt never does, so its Esc still reaches it.
            const atPrompt =
                !state.alive ||
                session().stopped ||
                (state.phase === 'idle' &&
                    term.buffer.active.type === 'normal' &&
                    term.modes.mouseTrackingMode === 'none');
            if (escLeaves(atPrompt, now - escAt)) {
                escAt = 0;
                e.preventDefault();
                toNavigate();
                return false;
            }
            escAt = now;
        }
        if (!isMac && e.ctrlKey && e.shiftKey && e.code === 'KeyC') {
            if (e.type === 'keydown' && term.hasSelection()) {
                e.preventDefault();
                void navigator.clipboard.writeText(term.getSelection());
            }
            return false;
        }
        if (!isMac && e.ctrlKey && e.shiftKey && e.code === 'KeyV') return false;
        return true;
    });

    let ws: WebSocket | null = null;
    let replaying = false;
    let snapshotNext = false;
    let failures = 0;
    let retryTimer = 0;
    let disposed = false;
    let onHello: (cols: number, rows: number) => void = () => {};
    const marks: Marks = { phase: 'unknown', sawCommand: false, commandAt: 0, promptAt: 0 };
    const decoder = new TextDecoder();
    let actedAt = 0;
    let echoLine = false;
    let failNext = 0;

    function viewed(): boolean {
        return wall.active && wall.onWall && (wall.focused === id || wall.maxed === id);
    }

    function ack(): void {
        if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ t: 'ack' }));
    }

    function raise(kind: Flag, text: string): void {
        if (replaying) return;
        if (state.flag && rank[state.flag.kind] > rank[kind]) return;
        if (kind !== 'unread') notify(session(), text);
        if (!viewed()) state.flag = { kind, text };
        else if (kind === 'fail') ack();
    }

    watch(viewed, (now) => {
        if (!now) return;
        ack();
        state.flag = null;
    });

    term.parser.registerOscHandler(133, (data) => {
        const mark = shellMark(marks, data, Date.now(), !replaying);
        state.phase = marks.phase;
        if (mark === 'command') {
            if (!replaying && state.flag?.kind !== 'alert') state.flag = null;
        } else if (mark) {
            raise(mark.kind, mark.text);
        }
        return true;
    });
    term.onBell(() => raise('alert', 'bel berbunyi'));
    term.onTitleChange((title) => (state.title = title));

    function scan(data: Uint8Array): void {
        const text = decoder.decode(data, { stream: true });
        if (marks.phase === 'idle' && Date.now() - Math.max(marks.promptAt, actedAt) > 500)
            raise('unread', 'output baru');
        let plain = text.replace(ansi, '').toLowerCase();
        // NOTE: the shell echoes a line sent with Enter; skip it so a keyword in the command itself is not an alert.
        if (echoLine) {
            const i = plain.indexOf('\n');
            echoLine = i < 0;
            plain = i < 0 ? '' : plain.slice(i + 1);
        }
        const words = keywords();
        if (!words.length) return;
        // shortcut: matches within one WebSocket chunk only, a keyword split across chunks is missed.
        const hit = words.find((w) => plain.includes(w));
        if (hit) raise('alert', `kata kunci: ${hit}`);
    }

    function send(data: string | Uint8Array<ArrayBuffer>): boolean {
        actedAt = Date.now();
        if (ws?.readyState !== WebSocket.OPEN || replaying) return false;
        if (typeof data === 'string' && data.includes('\r')) echoLine = true;
        ws.send(typeof data === 'string' ? encoder.encode(data) : data);
        return true;
    }

    function resizeTo(cols: number, rows: number): void {
        if (cols !== term.cols || rows !== term.rows) {
            actedAt = Date.now();
            term.resize(cols, rows);
        }
        if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ t: 'resize', cols, rows }));
    }

    function control(msg: { t: string; [k: string]: unknown }): void {
        switch (msg.t) {
            case 'hello':
                state.alive = msg.alive as boolean;
                state.code = (msg.code as number | undefined) ?? null;
                state.password = msg.echo === false;
                state.phase = marks.phase = 'unknown';
                replaying = true;
                failNext = (msg.fail as number | undefined) ?? 0;
                snapshotNext = true;
                term.reset();
                term.resize(msg.cols as number, msg.rows as number);
                break;
            case 'size':
                if (msg.cols !== term.cols || msg.rows !== term.rows)
                    term.resize(msg.cols as number, msg.rows as number);
                break;
            case 'exit':
                state.alive = false;
                state.code = msg.code as number;
                state.password = false;
                if (state.code !== 0) notify(session(), `gagal · exit ${state.code}`);
                break;
            case 'echo':
                state.password = msg.on === false;
                if (state.password) notify(session(), 'menunggu password');
                break;
        }
    }

    function connect(): void {
        clearTimeout(retryTimer);
        ws?.close(1000);
        if (disposed || session().stopped) return;

        const socket = new WebSocket(
            `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws/sessions/${id}`,
        );
        socket.binaryType = 'arraybuffer';
        ws = socket;
        socket.onopen = () => {
            failures = 0;
            state.connected = true;
        };
        socket.onmessage = (ev) => {
            if (typeof ev.data === 'string') {
                control(JSON.parse(ev.data) as { t: string });
                return;
            }
            const data = new Uint8Array(ev.data as ArrayBuffer);
            if (!snapshotNext) {
                term.write(data, () => scan(data));
                return;
            }
            snapshotNext = false;
            term.write(data, () => {
                replaying = false;
                if (failNext && viewed()) ack();
                else if (failNext && !state.flag) state.flag = { kind: 'fail', text: `gagal · exit ${failNext}` };
                onHello(term.cols, term.rows);
            });
        };
        socket.onclose = (ev) => {
            if (ws !== socket) return;
            state.connected = false;
            ws = null;
            if (disposed || ev.code === 1000) return;
            failures++;
            if (failures >= 3) refreshSessions();
            retryTimer = window.setTimeout(connect, Math.min(500 * 2 ** failures, 10_000));
        };
    }

    term.onData((d) => send(d));
    term.onBinary((d) => send(Uint8Array.from(d, (c) => c.charCodeAt(0))));
    term.onRender(measure);
    term.onResize(measure);

    function measure(): void {
        const screen = term.element?.querySelector<HTMLElement>('.xterm-screen');
        const w = parseFloat(screen?.style.width ?? '');
        const h = parseFloat(screen?.style.height ?? '');
        if (w > 0 && h > 0 && (w !== natural.w || h !== natural.h)) {
            natural.w = w;
            natural.h = h;
        }
    }

    watch([() => session().stopped, () => session().started_at], () => connect());

    onMounted(async () => {
        await fontsReady(sfMono);
        if (disposed || !host.value) return;
        term.open(host.value);
        // NOTE: Tab moves between tiles; a shell gets the keyboard only in focus mode, since xterm keeps Tab and Shift+Tab.
        term.textarea?.setAttribute('tabindex', '-1');
        measure();
        opened.value = true;
        connections.set(id, { term, send });
        connect();
    });

    onBeforeUnmount(() => {
        disposed = true;
        clearTimeout(retryTimer);
        ws?.close(1000);
        connections.delete(id);
        term.dispose();
    });

    return {
        term,
        fit,
        natural,
        opened,
        state,
        resizeTo,
        reconnect: connect,
        onHello: (fn: typeof onHello) => (onHello = fn),
    };
}
