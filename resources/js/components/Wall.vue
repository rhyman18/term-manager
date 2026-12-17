<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue';
import { usePage } from '@inertiajs/vue3';
import { IconPlayerPlay, IconPlus, IconX } from '@tabler/icons-vue';
import TerminalTile from './TerminalTile.vue';
import {
    cancelCloseAsk,
    confirmCloseAsk,
    dropOnClose,
    dropOnGrid,
    dropOnWorkspace,
    overAdd,
    overGrid,
    overTarget,
} from '../composables/useDrag';
import {
    focusSession,
    inView,
    openWorkspace,
    setAnimator,
    setView,
    startSession,
    viewWorkspace,
    visible,
    wall,
    wallTabs,
    workspaceName,
} from '../composables/useWall';
import ModeBar from './ModeBar.vue';
import { keys } from '../lib/hotkeys';
import { statusOf, worst } from '../lib/status';
import type { SharedProps } from '../types';

const page = usePage<SharedProps>();
const grid = ref<HTMLElement | null>(null);
const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)');

const shown = computed(() => visible());
const cols = computed(() => {
    const n = shown.value.length + 1;
    return n <= 4 ? 2 : n <= 9 ? 3 : 4;
});
const tabs = computed(() => wallTabs().map((t) => ({ ...t, color: worst(t.sessions.map(statusOf)) })));
const workspace = computed(() => wall.workspaces.find((w) => w.id === wall.view) ?? null);
const missing = computed(() => {
    const w = workspace.value;
    if (!w) return 0;
    const live = new Set(
        wall.sessions
            .filter((s) => s.workspace_id === w.id && !s.stopped && (wall.runtime[s.id]?.alive ?? s.alive))
            .map((s) => s.shortcut_id),
    );
    const known = new Set(page.props.shortcuts.map((s) => s.id));
    return w.shortcut_ids.filter((id) => known.has(id) && !live.has(id)).length;
});
const closing = computed(() => wall.sessions.find((s) => s.id === wall.closeAsk) ?? null);
const where = computed(() => (viewWorkspace() ? 'di ' + workspaceName(viewWorkspace()) : 'tanpa workspace'));

async function flip(mutate: () => void): Promise<void> {
    const before = new Map<string, DOMRect>();
    grid.value?.querySelectorAll<HTMLElement>('.tile, .addt').forEach((el) => {
        const r = el.getBoundingClientRect();
        if (r.width) before.set(el.dataset.id ?? '', r);
    });
    mutate();
    await nextTick();
    if (!grid.value || reduceMotion.matches) return;

    const ease = { duration: 220, easing: 'cubic-bezier(.2,.8,.2,1)' };
    grid.value.querySelectorAll<HTMLElement>('.tile, .addt').forEach((el) => {
        if (el.classList.contains('maxed')) return;
        el.getAnimations()
            .filter((a) => !(a instanceof CSSAnimation))
            .forEach((a) => a.cancel());
        const r = el.getBoundingClientRect();
        if (!r.width) return;
        const p = before.get(el.dataset.id ?? '');
        if (!p) {
            if (before.size)
                el.animate(
                    [
                        { opacity: 0, transform: 'scale(.96)' },
                        { opacity: 1, transform: 'none' },
                    ],
                    ease,
                );
            return;
        }
        const dx = p.left - r.left;
        const dy = p.top - r.top;
        const sx = p.width / r.width;
        const sy = p.height / r.height;
        const scaled = Math.abs(sx - 1) > 0.01 || Math.abs(sy - 1) > 0.01;
        if (Math.abs(dx) < 1 && Math.abs(dy) < 1 && !scaled) return;
        el.animate(
            [
                {
                    transformOrigin: '0 0',
                    transform: `translate(${dx}px, ${dy}px)` + (scaled ? ` scale(${sx}, ${sy})` : ''),
                },
                { transformOrigin: '0 0', transform: 'none' },
            ],
            ease,
        );
    });
}

function outside(e: MouseEvent): void {
    if (wall.focused && !wall.maxed && !(e.target as Element).closest('.tile.foc, .toast')) focusSession(null);
}

async function addShell(): Promise<void> {
    const row = await startSession(null, viewWorkspace());
    if (row) focusSession(row.id, true);
}

onMounted(() => {
    setAnimator(flip);
    document.addEventListener('mousedown', outside, true);
});

onBeforeUnmount(() => document.removeEventListener('mousedown', outside, true));
</script>

<template>
    <div class="wall" :class="{ maxed: wall.maxed, drag: wall.dragging }">
        <div v-show="!wall.maxed" class="wtabs">
            <div class="wtl" role="tablist" aria-label="Workspace di dinding">
                <button
                    v-for="t in tabs"
                    :id="`wt-${t.key}`"
                    :key="t.key"
                    type="button"
                    class="wt"
                    role="tab"
                    :aria-selected="wall.view === t.key"
                    :class="{ over: wall.over === `wt-${t.key}` }"
                    @click="setView(t.key)"
                    @dragover="t.key !== 'all' && overTarget($event, `wt-${t.key}`, t.key === 'none' ? null : t.key)"
                    @drop="t.key !== 'all' && dropOnWorkspace($event, t.key === 'none' ? null : t.key)"
                >
                    <span>{{ t.label }}</span>
                    <template v-if="t.color">
                        <span class="dot" :style="{ background: t.color }" /><span class="vh">butuh perhatian</span>
                    </template>
                    <span class="n">{{ t.sessions.length }}</span>
                </button>
            </div>
            <div
                v-if="wall.dragging || closing"
                class="dz"
                :class="{ over: wall.over === 'close', ask: closing }"
                @dragover="overTarget($event, 'close')"
                @drop="dropOnClose"
                @keydown.esc="cancelCloseAsk"
            >
                <template v-if="closing">
                    <span id="dz-q">Tutup “{{ closing.name }}”? Proses di dalamnya ikut dihentikan.</span>
                    <button id="dz-yes" type="button" class="dangerf" aria-describedby="dz-q" @click="confirmCloseAsk">
                        <IconX class="ic" />Ya, tutup
                    </button>
                    <button type="button" @click="cancelCloseAsk">Batal</button>
                </template>
                <template v-else><IconX class="ic" />Lepas di sini untuk menutup</template>
            </div>
            <div v-else-if="workspace && shown.length && missing" class="wact">
                <button type="button" @click="openWorkspace(workspace)">
                    <IconPlayerPlay class="ic" />Jalankan yang belum jalan ({{ missing }})
                </button>
            </div>
        </div>

        <div v-if="!shown.length && !wall.maxed" class="empty">
            <p v-if="wall.view === 'all'">Belum ada sesi. Mulai shell di bawah, atau buka workspace dari sidebar.</p>
            <p v-else>Tidak ada sesi berjalan di sini.</p>
            <button v-if="workspace" type="button" class="pri" @click="openWorkspace(workspace)">
                <IconPlayerPlay class="ic" />Jalankan {{ workspace.name }}
            </button>
        </div>

        <div
            ref="grid"
            class="grid"
            :class="{ hasfoc: wall.focused && !wall.maxed }"
            :style="{ '--cols': cols, '--ratio': wall.ratio || undefined }"
            @dragover="overGrid"
            @drop="dropOnGrid"
        >
            <TerminalTile
                v-for="s in wall.sessions"
                :key="s.id"
                :session="s"
                :index="shown.indexOf(s)"
                :total="shown.length"
                :shown="inView(s)"
                :sf-mono="page.props.sf_mono"
            />
            <button
                v-show="!wall.maxed && !wall.mode"
                id="add-tile"
                type="button"
                class="addt"
                data-id="add"
                :aria-label="`Sesi baru: shell ${where}`"
                @click="addShell"
                @dragover="overAdd"
            >
                <span class="sk" aria-hidden="true">
                    <span v-for="w in ['46%', '72%', '30%', '58%']" :key="w" class="skl" :style="{ width: w }" />
                </span>
                <span class="addc">
                    <IconPlus class="ic" />
                    <span class="addl">Sesi baru</span>
                    <span class="adds">Shell {{ where }} · {{ keys.palette }} untuk shortcut</span>
                </span>
                <span class="addu" aria-hidden="true"><span class="skl" /></span>
            </button>
        </div>
        <ModeBar v-if="wall.mode && !wall.maxed" />
        <div id="drag-ghost" class="gchip" aria-hidden="true"><span class="tally" /><span /></div>
    </div>
</template>
