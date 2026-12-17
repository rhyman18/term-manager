<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import {
    enterMode,
    launchShortcut,
    openWorkspace,
    restoreAll,
    showSession,
    startSession,
    viewWorkspace,
    wall,
    workspaceName,
} from '../composables/useWall';
import { keys } from '../lib/hotkeys';
import { statusOf } from '../lib/status';
import type { Session, SharedProps } from '../types';

interface Item {
    group: 'Sesi' | 'Shortcut' | 'Workspace' | 'Aksi';
    label: string;
    sub: string;
    run: () => unknown;
}

const caps: Record<Item['group'], number> = { Sesi: 4, Shortcut: 5, Workspace: 3, Aksi: 7 };
const ended = (s: Session) => ['fail', 'done', 'exited'].includes(statusOf(s).kind);

const page = usePage<SharedProps>();
const dialog = ref<HTMLDialogElement | null>(null);
const input = ref<HTMLInputElement | null>(null);
const query = ref('');
const active = ref(0);

function onWall(run: () => unknown): () => unknown {
    return () => (wall.onWall ? run() : router.visit('/?ws=' + wall.view, { onSuccess: () => void run() }));
}

async function newShell(): Promise<void> {
    const row = await startSession(null, viewWorkspace());
    if (!row) return;
    showSession(row);
}

function live(id: number): number {
    return wall.sessions.filter((s) => s.workspace_id === id && !s.stopped).length;
}

const all = computed<Item[]>(() => {
    const shortcuts = [...page.props.shortcuts].sort(
        (a, b) =>
            Number(b.favorite) - Number(a.favorite) ||
            (b.last_used_at ?? '').localeCompare(a.last_used_at ?? '') ||
            a.name.localeCompare(b.name),
    );
    const stopped = wall.sessions.filter((s) => s.stopped).length;

    return [
        ...wall.sessions.map((s) => ({
            group: 'Sesi' as const,
            label: s.name,
            sub: `${workspaceName(s.workspace_id)} · ${statusOf(s).text}`,
            run: () => showSession(s),
        })),
        ...shortcuts.map((s) => ({
            group: 'Shortcut' as const,
            label: s.name,
            sub: s.command || 'shell',
            run: () => launchShortcut(s, wall.onWall),
        })),
        ...page.props.workspaces.map((w) => ({
            group: 'Workspace' as const,
            label: w.name,
            sub: live(w.id) ? `${live(w.id)} run · buka` : `${w.shortcut_ids.length} shortcut · jalankan`,
            run: () =>
                router.visit('/?ws=' + w.id, {
                    onSuccess: () => {
                        if (!live(w.id)) void openWorkspace(w);
                    },
                }),
        })),
        { group: 'Aksi', label: 'Shell baru', sub: '', run: onWall(newShell) },
        ...(stopped
            ? [{ group: 'Aksi' as const, label: `Pulihkan ${stopped} sesi`, sub: '', run: onWall(restoreAll) }]
            : []),
        { group: 'Aksi', label: 'Broadcast', sub: keys.broadcast, run: () => enterMode('broadcast') },
        { group: 'Aksi', label: 'Tutup sesi (pilih dengan checkbox)', sub: '', run: () => enterMode('close') },
        {
            group: 'Aksi',
            label: 'Tutup sesi gagal & selesai',
            sub: 'tercentang, bisa diubah',
            run: () => enterMode('close', 'all', ended),
        },
        {
            group: 'Aksi',
            label: 'Shortcut baru',
            sub: '',
            run: () => {
                router.visit('/manage?tab=shortcuts', { onSuccess: () => (wall.newShortcut = true) });
            },
        },
        {
            group: 'Aksi',
            label: 'Manage',
            sub: 'shortcut, workspace, sampah, pengaturan',
            run: () => router.visit('/manage'),
        },
        { group: 'Aksi', label: 'Pengaturan', sub: '', run: () => router.visit('/manage?tab=settings') },
        ...(wall.install
            ? [{ group: 'Aksi' as const, label: 'Install aplikasi', sub: '', run: () => wall.install?.prompt() }]
            : []),
    ];
});

function score(q: string, text: string): number {
    const t = text.toLowerCase();
    const at = t.indexOf(q);
    if (at >= 0) return at === 0 ? 0 : 1;
    let j = 0;
    for (const c of t) if (c === q[j]) j++;

    return j === q.length ? 2 : -1;
}

const items = computed<Item[]>(() => {
    const q = query.value.trim().toLowerCase();
    if (!q) {
        const seen: Record<string, number> = {};
        return all.value.filter((x) => (seen[x.group] = (seen[x.group] ?? 0) + 1) <= caps[x.group]);
    }

    const top = all.value
        .map((x) => {
            const label = score(q, x.label);
            return { x, rank: label >= 0 ? label : x.sub.toLowerCase().includes(q) ? 3 : -1 };
        })
        .filter((r) => r.rank >= 0)
        .sort((a, b) => a.rank - b.rank)
        .slice(0, 14)
        .map((r) => r.x);
    const order = [...new Set(top.map((x) => x.group))];

    return top.sort((a, b) => order.indexOf(a.group) - order.indexOf(b.group));
});

const groups = computed(() => {
    const out: { name: string; rows: { item: Item; index: number }[] }[] = [];
    items.value.forEach((item, index) => {
        const last = out[out.length - 1];
        if (last?.name === item.group) last.rows.push({ item, index });
        else out.push({ name: item.group, rows: [{ item, index }] });
    });
    return out;
});

watch(query, () => (active.value = 0));

watch(
    () => wall.palette,
    async (open) => {
        const el = dialog.value;
        if (!el) return;
        if (!open) {
            if (el.open) el.close();
            return;
        }
        query.value = '';
        active.value = 0;
        if (!el.open) el.showModal();
        await nextTick();
        input.value?.focus();
    },
);

function move(step: number): void {
    const n = items.value.length;
    if (!n) return;
    active.value = (active.value + step + n) % n;
    void nextTick(() => document.getElementById(`pal-o-${active.value}`)?.scrollIntoView({ block: 'nearest' }));
}

function choose(item: Item | undefined): void {
    if (!item) return;
    wall.palette = false;
    dialog.value?.close();
    void item.run();
}

function onKey(e: KeyboardEvent): void {
    if (e.isComposing) return;
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault();
        move(e.key === 'ArrowDown' ? 1 : -1);
    } else if (e.key === 'Enter') {
        e.preventDefault();
        choose(items.value[active.value]);
    } else if (e.key === 'Escape') {
        e.preventDefault();
        wall.palette = false;
    }
}

// NOTE: the close event is queued and can arrive after the palette was opened again.
function onClose(): void {
    if (!dialog.value?.open) wall.palette = false;
}

function onBackdrop(e: MouseEvent): void {
    if (e.target === dialog.value) wall.palette = false;
}
</script>

<template>
    <dialog ref="dialog" class="pal" aria-label="Command palette" closedby="any" @close="onClose" @click="onBackdrop">
        <input
            ref="input"
            v-model="query"
            role="combobox"
            aria-expanded="true"
            aria-controls="pal-list"
            aria-autocomplete="list"
            :aria-activedescendant="items.length ? `pal-o-${active}` : undefined"
            aria-label="Cari"
            autocomplete="off"
            spellcheck="false"
            placeholder="Ketik nama sesi, shortcut, workspace, atau aksi"
            @keydown="onKey"
        />
        <div id="pal-list" role="listbox" aria-label="Hasil">
            <div v-for="g in groups" :key="g.name" role="group" :aria-labelledby="`pal-g-${g.name}`">
                <div :id="`pal-g-${g.name}`" class="grp" role="presentation">{{ g.name }}</div>
                <div
                    v-for="r in g.rows"
                    :id="`pal-o-${r.index}`"
                    :key="r.index"
                    class="it"
                    :class="{ act: r.index === active }"
                    role="option"
                    :aria-selected="r.index === active"
                    @click="choose(r.item)"
                    @mousemove="active = r.index"
                >
                    <span class="lbl">{{ r.item.label }}</span>
                    <span v-if="r.item.sub" class="sub">{{ r.item.sub }}</span>
                </div>
            </div>
            <p v-if="!items.length" class="none">Tidak ada yang cocok. Coba nama shortcut, sesi, atau workspace.</p>
        </div>
    </dialog>
</template>
