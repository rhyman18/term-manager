import { nextTick } from 'vue';
import { api, errorText } from '../lib/api';
import { statusOf } from '../lib/status';
import { animate, closeSessions, moveSession, showToast, visible, wall } from './useWall';
import type { Session } from '../types';

let source: string | null = null;
let origin: string[] = [];
let dropped = false;
let lockUntil = 0;
let nudging = false;

function ids(): string[] {
    return wall.sessions.map((s) => s.id);
}

function ordered(order: string[]): Session[] {
    const by = new Map(wall.sessions.map((s) => [s.id, s]));
    const known = new Set(order);
    return [...order.flatMap((id) => by.get(id) ?? []), ...wall.sessions.filter((s) => !known.has(s.id))];
}

function restore(order: string[]): Promise<void> {
    if (ids().join() === order.join()) return Promise.resolve();
    return animate(() => (wall.sessions = ordered(order)));
}

function place(id: string, target: string, after: boolean): Promise<void> | null {
    const view = visible();
    const from = view.findIndex((s) => s.id === id);
    const rest = view.filter((s) => s.id !== id);
    const t = rest.findIndex((s) => s.id === target);
    if (from < 0 || t < 0 || t + (after ? 1 : 0) === from) return null;
    const at = t + (after ? 1 : 0);
    const moved = [...rest.slice(0, at), view[from], ...rest.slice(at)];
    // NOTE: only the slots this tab already holds are reordered, so sessions of other workspaces keep their places.
    const shown = new Set(view);
    const slots = wall.sessions.flatMap((s, i) => (shown.has(s) ? [i] : []));
    const next = [...wall.sessions];
    slots.forEach((slot, k) => (next[slot] = moved[k]));
    return animate(() => (wall.sessions = next));
}

async function save(prev: string[]): Promise<void> {
    const order = ids();
    if (order.join() === prev.join()) return;
    try {
        await api('PUT', '/sessions/order', { ids: order });
    } catch (err) {
        await restore(prev);
        showToast(errorText(err));
    }
}

function clearOver(): void {
    wall.over = null;
}

export function dragStart(e: DragEvent, s: Session): void {
    const ghost = document.getElementById('drag-ghost');
    if (!e.dataTransfer || !ghost) return;
    (ghost.firstElementChild as HTMLElement).style.background = statusOf(s).color ?? '';
    ghost.lastElementChild!.textContent = s.name;
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', s.name);
    e.dataTransfer.setDragImage(ghost, -14, -10);
    source = s.id;
    origin = ids();
    dropped = false;
    document.addEventListener('dragover', clearOver, true);
    // NOTE: Chrome cancels a drag whose source changes inside dragstart, so the placeholder starts a tick later.
    setTimeout(() => {
        if (source !== s.id) return;
        wall.dragging = s.id;
        wall.focused = null;
        wall.closeAsk = null;
    }, 0);
}

export function dragEnd(): void {
    document.removeEventListener('dragover', clearOver, true);
    if (!dropped) void restore(origin);
    source = null;
    wall.dragging = null;
    wall.over = null;
}

export function overTile(e: DragEvent, target: string): void {
    const id = source;
    if (!id) return;
    e.preventDefault();
    if (target === id || Date.now() < lockUntil) return;
    const order = ids();
    if (place(id, target, order.indexOf(id) < order.indexOf(target))) lockUntil = Date.now() + 240;
}

export function overAdd(e: DragEvent): void {
    const id = source;
    if (!id) return;
    e.preventDefault();
    const last = visible()
        .filter((s) => s.id !== id)
        .at(-1);
    if (last && Date.now() >= lockUntil && place(id, last.id, true)) lockUntil = Date.now() + 240;
}

export function overGrid(e: DragEvent): void {
    if (source) e.preventDefault();
}

function ownWorkspace(workspaceId: number | null | undefined): boolean {
    return workspaceId !== undefined && wall.sessions.find((s) => s.id === source)?.workspace_id === workspaceId;
}

export function overTarget(e: DragEvent, key: string, workspaceId?: number | null): void {
    if (!source || ownWorkspace(workspaceId)) return;
    e.preventDefault();
    wall.over = key;
    void restore(origin);
}

export function dropOnGrid(e: DragEvent): void {
    if (!source) return;
    e.preventDefault();
    dropped = true;
    void save(origin);
}

export function dropOnWorkspace(e: DragEvent, workspaceId: number | null): void {
    const id = source;
    if (!id || ownWorkspace(workspaceId)) return;
    e.preventDefault();
    dropped = true;
    void restore(origin).then(() => moveSession(id, workspaceId));
}

export function dropOnClose(e: DragEvent): void {
    const id = source;
    if (!id) return;
    e.preventDefault();
    dropped = true;
    void restore(origin);
    wall.closeAsk = id;
    void nextTick(() => document.getElementById('dz-yes')?.focus());
}

export function cancelCloseAsk(): void {
    const id = wall.closeAsk;
    wall.closeAsk = null;
    if (id) void nextTick(() => document.querySelector<HTMLElement>(`.tile[data-id="${id}"]`)?.focus());
}

export async function confirmCloseAsk(): Promise<void> {
    const s = wall.sessions.find((x) => x.id === wall.closeAsk);
    if (!s) {
        wall.closeAsk = null;
        return;
    }
    if ((await closeSessions([s.id], `“${s.name}”`)) && wall.closeAsk === s.id) wall.closeAsk = null;
}

export async function nudge(id: string, step: 1 | -1): Promise<void> {
    if (nudging) return;
    const list = visible();
    const i = list.findIndex((s) => s.id === id);
    const next = list[i + step];
    if (i < 0) return;
    if (!next) {
        showToast(`“${list[i].name}” sudah di posisi ${step < 0 ? 'pertama' : 'terakhir'}.`);
        return;
    }
    nudging = true;
    try {
        const prev = ids();
        await place(id, next.id, step > 0);
        document.querySelector<HTMLElement>(`.tile[data-id="${id}"]`)?.focus();
        await save(prev);
    } finally {
        nudging = false;
    }
}
