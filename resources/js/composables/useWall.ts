import { nextTick, reactive } from 'vue';
import { router } from '@inertiajs/vue3';
import { api, errorText } from '../lib/api';
import type { Relaunch, Session, Shortcut, View, Workspace } from '../types';

export type Flag = 'fail' | 'alert' | 'done' | 'unread';

export type Mode = 'broadcast' | 'close' | null;

export interface InstallPrompt extends Event {
    prompt(): Promise<void>;
}

export interface Runtime {
    connected: boolean;
    alive: boolean;
    code: number | null;
    password: boolean;
    phase: 'unknown' | 'idle' | 'running';
    flag: { kind: Flag; text: string } | null;
    title: string;
}

interface Toast {
    message: string;
    action?: { label: string; run: () => void };
}

export const wall = reactive({
    sessions: [] as Session[],
    workspaces: [] as Workspace[],
    runtime: {} as Record<string, Runtime>,
    view: 'all' as View,
    focused: null as string | null,
    cursor: null as string | null,
    focusAnim: 0,
    maxed: null as string | null,
    fullscreen: false,
    confirm: null as string | null,
    dragging: null as string | null,
    over: null as string | null,
    closeAsk: null as string | null,
    ratio: 0,
    onWall: false,
    active: false,
    notify: false,
    palette: false,
    install: null as InstallPrompt | null,
    mode: null as Mode,
    picked: new Set<string>(),
    newShortcut: false,
    toast: null as Toast | null,
});

export function trackActive(): void {
    wall.active = document.visibilityState === 'visible' && document.hasFocus();
}

let animator: (mutate: () => void) => Promise<void> = async (mutate) => mutate();
let toastTimer = 0;
let saveTimer = 0;

export function setAnimator(fn: typeof animator): void {
    animator = fn;
}

export function animate(mutate: () => void): Promise<void> {
    return animator(mutate);
}

export function blank(alive: boolean): Runtime {
    return { connected: false, alive, code: null, password: false, phase: 'unknown', flag: null, title: '' };
}

export function runtime(id: string): Runtime {
    wall.runtime[id] ??= blank(true);
    return wall.runtime[id];
}

export function syncSessions(list: Session[]): void {
    if (wall.dragging) {
        return;
    }
    wall.sessions = list;
    const ids = new Set(list.map((s) => s.id));
    if (wall.focused && !ids.has(wall.focused)) wall.focused = null;
    if (wall.maxed && !ids.has(wall.maxed)) wall.maxed = null;
    if (wall.confirm && !ids.has(wall.confirm)) wall.confirm = null;
}

export function parseView(v: string | null | undefined): View {
    if (v === 'all' || v === 'none') return v;
    const id = Number(v);
    return Number.isInteger(id) && id > 0 ? id : 'all';
}

export function inView(s: Session, view: View = wall.view): boolean {
    return view === 'all' || (s.workspace_id ?? 'none') === view;
}

export function visible(): Session[] {
    return wall.sessions.filter((s) => inView(s));
}

export function cells(): string[] {
    const ids = visible().map((s) => s.id);
    return wall.mode ? ids : [...ids, 'add'];
}

export function cursorId(): string | null {
    const list = cells();
    return wall.cursor && list.includes(wall.cursor) ? wall.cursor : (list[0] ?? null);
}

export function viewWorkspace(): number | null {
    return typeof wall.view === 'number' ? wall.view : null;
}

export function showToast(message: string, action?: Toast['action']): void {
    wall.toast = { message, action };
    clearTimeout(toastTimer);
    toastTimer = window.setTimeout(() => (wall.toast = null), 10_000);
}

export function setMode(mode: Mode, picked: string[] = []): void {
    wall.mode = mode;
    wall.picked = new Set(picked);
    wall.confirm = null;
    if (mode) {
        wall.maxed = null;
        wall.focused = null;
    }
}

export function enterMode(mode: NonNullable<Mode>, view: View = wall.view, pick?: (s: Session) => boolean): void {
    const apply = () => {
        if (wall.view !== view) setView(view);
        setMode(
            mode,
            pick
                ? visible()
                      .filter(pick)
                      .map((s) => s.id)
                : [],
        );
    };
    if (wall.onWall) apply();
    else router.visit('/?ws=' + view, { onSuccess: apply });
}

export function toggleMode(mode: NonNullable<Mode>): void {
    if (wall.mode === mode) setMode(null);
    else enterMode(mode);
}

export function togglePick(id: string): void {
    if (wall.picked.has(id)) wall.picked.delete(id);
    else wall.picked.add(id);
}

export function setView(view: View): void {
    wall.view = view;
    wall.picked.clear();
    wall.focused = null;
    wall.confirm = null;
    wall.closeAsk = null;
    wall.maxed = null;
    router.replace({ url: '/?ws=' + view, preserveState: true, preserveScroll: true });
    clearTimeout(saveTimer);
    saveTimer = window.setTimeout(() => {
        api('PUT', '/settings', { wall_view: String(view) }).catch((err) => console.warn('wall: view not saved', err));
    }, 500);
}

export function focusSession(id: string | null, anim = false): void {
    if (id && wall.mode) setMode(null);
    wall.focused = id;
    if (id && wall.runtime[id]) wall.runtime[id].flag = null;
    if (id && anim) wall.focusAnim++;
}

export function askClose(id: string): void {
    wall.confirm = id;
    void nextTick(() => document.getElementById('tcf-yes')?.focus());
}

export function toNavigate(): void {
    const id = wall.focused;
    if (wall.maxed) void unmaximize();
    else if (id) {
        focusSession(null);
        document.querySelector<HTMLElement>(`.tile[data-id="${id}"]`)?.focus();
    }
}

export function maximize(id: string): void {
    const s = wall.sessions.find((x) => x.id === id);
    if (!s) return;
    if (wall.view !== 'all' && !inView(s)) wall.view = s.workspace_id ?? 'none';
    wall.confirm = null;
    if (wall.mode) setMode(null);
    wall.focused = id;
    wall.maxed = id;
    if (wall.runtime[id]) wall.runtime[id].flag = null;
}

export function showSession(s: Session): void {
    const go = () => {
        if (!inView(s)) setView(s.workspace_id ?? 'none');
        if (wall.maxed) maximize(s.id);
        else focusSession(s.id, true);
    };
    if (wall.onWall) go();
    else router.visit('/?ws=' + (s.workspace_id ?? 'none'), { onSuccess: go });
}

export function reveal(s: Session): void {
    if (wall.onWall) {
        maximize(s.id);
        return;
    }
    router.visit('/?ws=' + (s.workspace_id ?? 'none'), { onSuccess: () => maximize(s.id) });
}

function watched(s: Session): boolean {
    return wall.active && wall.onWall && inView(s) && (!wall.maxed || wall.maxed === s.id);
}

export function notify(s: Session, body: string): void {
    if (!wall.notify || typeof Notification === 'undefined' || Notification.permission !== 'granted' || watched(s)) {
        return;
    }
    const n = new Notification(s.name, { body, tag: s.id });
    n.onclick = () => {
        window.focus();
        reveal(s);
        n.close();
    };
}

export async function unmaximize(): Promise<void> {
    if (document.fullscreenElement) await document.exitFullscreen().catch(() => {});
    wall.confirm = null;
    wall.focused = null;
    wall.maxed = null;
}

export async function toggleFullscreen(): Promise<void> {
    if (document.fullscreenElement) {
        await document.exitFullscreen().catch(() => {});
        return;
    }
    const tile = document.querySelector<HTMLElement>('.tile.maxed');
    if (!tile) return;
    try {
        await tile.requestFullscreen({ navigationUI: 'hide' });
        await keyboard()
            ?.lock(['Escape'])
            .catch(() => {});
    } catch (err) {
        console.warn('wall: fullscreen refused', err);
    }
}

export function keyboard(): { lock(keys: string[]): Promise<void>; unlock(): void } | undefined {
    return (navigator as Navigator & { keyboard?: { lock(keys: string[]): Promise<void>; unlock(): void } }).keyboard;
}

export interface WallTab {
    key: View;
    label: string;
    sessions: Session[];
}

export function wallTabs(): WallTab[] {
    const tabs: WallTab[] = [{ key: 'all', label: 'Semua', sessions: wall.sessions }];
    for (const w of wall.workspaces) {
        const sessions = wall.sessions.filter((s) => s.workspace_id === w.id);
        if (sessions.length || wall.view === w.id) tabs.push({ key: w.id, label: w.name, sessions });
    }
    const none = wall.sessions.filter((s) => s.workspace_id === null);
    if (none.length || wall.view === 'none' || wall.dragging) {
        tabs.push({ key: 'none', label: 'Tanpa workspace', sessions: none });
    }

    return tabs;
}

function refreshShortcuts(): void {
    router.reload({ only: ['shortcuts'] });
}

let sessionsReload = 0;
export function refreshSessions(): void {
    clearTimeout(sessionsReload);
    sessionsReload = window.setTimeout(() => router.reload({ only: ['sessions'] }), 300);
}

function upsert(rows: Session[]): void {
    for (const row of rows) {
        const i = wall.sessions.findIndex((s) => s.id === row.id);
        if (i >= 0) wall.sessions[i] = row;
        else wall.sessions.push(row);
    }
}

export async function startSession(shortcut: Shortcut | null, workspaceId: number | null): Promise<Session | null> {
    try {
        const row = await api<Session>('POST', '/sessions', {
            shortcut_id: shortcut?.id ?? null,
            workspace_id: workspaceId,
        });
        await animate(() => upsert([row]));
        if (shortcut) refreshShortcuts();
        return row;
    } catch (err) {
        showToast(errorText(err));
        return null;
    }
}

export async function launchShortcut(s: Shortcut, onWall: boolean): Promise<void> {
    const ws = viewWorkspace();
    const row = await startSession(s, ws);
    if (!row) return;
    if (onWall) {
        if (wall.maxed) maximize(row.id);
        else focusSession(row.id, true);
        return;
    }
    showToast(`“${s.name}” berjalan di ${workspaceName(ws)}.`, {
        label: 'Lihat',
        run: () => router.visit('/?ws=' + (ws ?? 'none'), { onSuccess: () => focusSession(row.id, true) }),
    });
}

export async function openWorkspace(w: Workspace): Promise<void> {
    try {
        const rows = await api<Session[]>('POST', `/workspaces/${w.id}/open`);
        if (wall.view !== w.id) setView(w.id);
        await animate(() => upsert(rows));
        if (rows.length) {
            refreshShortcuts();
            showToast(`Workspace “${w.name}”: ${rows.length} sesi dijalankan.`);
        } else if (!w.shortcut_ids.length) {
            showToast(`Workspace “${w.name}” belum punya shortcut.`, {
                label: 'Atur',
                run: () => router.visit('/manage?tab=workspaces'),
            });
        }
    } catch (err) {
        showToast(errorText(err));
    }
}

export async function closeSessions(ids: string[], label?: string): Promise<boolean> {
    try {
        const res = await api<{ closed: string[]; relaunch: Relaunch[] }>('POST', '/sessions/close', { ids });
        const gone = new Set(res.closed);
        const at = visible().findIndex((s) => gone.has(s.id));
        if (wall.maxed && gone.has(wall.maxed)) await unmaximize();
        await animate(() => {
            wall.sessions = wall.sessions.filter((s) => !gone.has(s.id));
            if (wall.focused && gone.has(wall.focused)) wall.focused = null;
            wall.confirm = null;
        });
        for (const id of gone) delete wall.runtime[id];
        if (at >= 0) {
            const next = visible()[Math.min(at, visible().length - 1)];
            const el = next ? document.querySelector<HTMLElement>(`.tile[data-id="${next.id}"]`) : null;
            (el ?? document.getElementById('add-tile'))?.focus();
        }
        showToast(`${label ?? res.closed.length + ' sesi'} ditutup.`, {
            label: 'Jalankan lagi',
            run: () => relaunch(res.relaunch),
        });
        return true;
    } catch (err) {
        showToast(errorText(err));
        return false;
    }
}

async function relaunch(items: Relaunch[]): Promise<void> {
    const rows: Session[] = [];
    for (const item of items) {
        try {
            rows.push(
                await api<Session>('POST', '/sessions', {
                    shortcut_id: item.shortcut_id,
                    workspace_id: item.workspace_id,
                }),
            );
        } catch (err) {
            showToast(`“${item.name}”: ${errorText(err)}`);
        }
    }
    await animate(() => upsert(rows));
}

export async function moveSession(id: string, workspaceId: number | null, undo = true): Promise<void> {
    const s = wall.sessions.find((x) => x.id === id);
    if (!s || s.workspace_id === workspaceId) return;
    const prev = s.workspace_id;
    await animate(() => (s.workspace_id = workspaceId));
    try {
        await api('PATCH', `/sessions/${id}`, { workspace_id: workspaceId });
        if (undo) {
            showToast(`“${s.name}” dipindah ke ${workspaceName(workspaceId)}.`, {
                label: 'Urungkan',
                run: () => moveSession(id, prev, false),
            });
        }
    } catch (err) {
        await animate(() => (s.workspace_id = prev));
        showToast(errorText(err));
    }
}

export async function restartSession(id: string): Promise<void> {
    try {
        upsert([await api<Session>('POST', `/sessions/${id}/restart`)]);
    } catch (err) {
        showToast(errorText(err));
    }
}

export async function restoreAll(): Promise<void> {
    try {
        const rows = await api<Session[]>('POST', '/sessions/restore');
        upsert(rows);
        showToast(`${rows.length} sesi dipulihkan.`);
    } catch (err) {
        showToast(errorText(err));
    }
}

export function workspaceName(id: number | null): string {
    return wall.workspaces.find((w) => w.id === id)?.name ?? 'Tanpa workspace';
}
