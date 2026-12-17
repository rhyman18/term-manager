<script setup lang="ts">
import { computed } from 'vue';
import { Link, router, usePage } from '@inertiajs/vue3';
import {
    IconAdjustmentsHorizontal,
    IconClock,
    IconHistory,
    IconLayoutGrid,
    IconPlayerPlay,
    IconPlus,
    IconStack2,
    IconStarFilled,
} from '@tabler/icons-vue';
import {
    focusSession,
    restoreAll,
    setView,
    showToast,
    startSession,
    viewWorkspace,
    wall,
    workspaceName,
} from '../composables/useWall';
import { statusOf, worst } from '../lib/status';
import type { SharedProps, Shortcut } from '../types';

const page = usePage<SharedProps>();
const onWall = computed(() => page.component === 'Dashboard');
const stopped = computed(() => wall.sessions.filter((s) => s.stopped).length);
const alert = computed(() => worst(wall.sessions.map(statusOf)));
const workspaces = computed(() => page.props.workspaces.slice(0, page.props.settings.sidebar_workspaces));
const shortcuts = computed(() => {
    const all = page.props.shortcuts;
    const recent = all
        .filter((s) => !s.favorite && s.last_used_at)
        .sort((a, b) => (b.last_used_at ?? '').localeCompare(a.last_used_at ?? ''));
    return all
        .filter((s) => s.favorite)
        .concat(recent)
        .slice(0, page.props.settings.sidebar_shortcuts);
});

function live(id: number): number {
    return wall.sessions.filter((s) => s.workspace_id === id && !s.stopped).length;
}

function openTab(id: number): void {
    if (onWall.value) setView(id);
    else router.visit('/?ws=' + id);
}

async function launch(s: Shortcut): Promise<void> {
    const ws = viewWorkspace();
    const row = await startSession(s, ws);
    if (!row) return;
    if (onWall.value) {
        focusSession(row.id, true);
        return;
    }
    showToast(`“${s.name}” berjalan di ${workspaceName(ws)}.`, {
        label: 'Lihat',
        run: () => router.visit('/?ws=' + (ws ?? 'none'), { onSuccess: () => focusSession(row.id, true) }),
    });
}

function newShortcut(): void {
    wall.newShortcut = true;
    router.visit('/manage?tab=shortcuts');
}
</script>

<template>
    <aside class="rail">
        <div class="brand">
            <span>Term Manager</span><span class="live" aria-hidden="true" />
            <span class="kbd">{{ page.props.host }}</span>
        </div>

        <nav class="nav" aria-label="Halaman">
            <Link class="nb" :href="`/?ws=${wall.view}`" :aria-current="onWall ? 'page' : undefined">
                <IconLayoutGrid class="ic" /><span>Dinding</span>
                <template v-if="alert">
                    <span class="dot" :style="{ background: alert }" /><span class="vh"
                        >ada sesi yang butuh perhatian</span
                    >
                </template>
                <span class="n">{{ wall.sessions.length }}</span>
            </Link>
            <Link class="nb" href="/manage" :aria-current="page.component === 'Manage' ? 'page' : undefined">
                <IconAdjustmentsHorizontal class="ic" /><span>Manage</span>
            </Link>
        </nav>

        <div v-if="stopped" class="restore">
            <strong>Server dimulai ulang</strong>
            <span class="note">{{ stopped }} sesi dari sebelumnya bisa dipulihkan.</span>
            <button type="button" @click="restoreAll"><IconHistory class="ic" />Pulihkan semua</button>
        </div>

        <section class="sec">
            <h2>Workspace</h2>
            <button
                v-for="w in workspaces"
                :key="w.id"
                type="button"
                class="row"
                :aria-current="onWall && wall.view === w.id ? 'true' : undefined"
                :aria-label="`Lihat workspace ${w.name}, ${w.shortcut_ids.length} shortcut${live(w.id) ? ', ' + live(w.id) + ' sesi berjalan' : ''}`"
                @click="openTab(w.id)"
            >
                <IconStack2 class="ic" />
                <span class="t"><span class="nm">{{ w.name }}</span></span>
                <span class="n">{{ live(w.id) ? live(w.id) + ' jalan' : w.shortcut_ids.length }}</span>
            </button>
            <p v-if="!page.props.workspaces.length" class="note">Belum ada workspace.</p>
            <Link class="more" href="/manage?tab=workspaces">Semua workspace ({{ page.props.workspaces.length }})</Link>
        </section>

        <section class="sec">
            <h2>Shortcut <span>favorit, lalu terbaru</span></h2>
            <button
                v-for="s in shortcuts"
                :key="s.id"
                type="button"
                class="row"
                :aria-label="`Jalankan ${s.name}`"
                @click="launch(s)"
            >
                <component :is="s.favorite ? IconStarFilled : IconClock" class="ic" />
                <span class="t"
                    ><span class="nm">{{ s.name }}</span><span class="sub">{{ s.command || 'shell' }}</span></span
                >
                <IconPlayerPlay class="ic go" />
            </button>
            <p v-if="!shortcuts.length" class="note">Favoritkan shortcut agar selalu tampil di sini.</p>
            <Link class="more" href="/manage?tab=shortcuts">Semua shortcut ({{ page.props.shortcuts.length }})</Link>
        </section>

        <button type="button" style="align-self: flex-start" @click="newShortcut">
            <IconPlus class="ic" />Shortcut baru
        </button>
    </aside>
</template>
