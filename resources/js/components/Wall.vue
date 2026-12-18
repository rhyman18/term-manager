<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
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
    cells,
    cursorId,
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
import { neighbor, wallGrid } from '../lib/grid';
import { keys } from '../lib/hotkeys';
import { statusOf, worst } from '../lib/status';
import type { SharedProps } from '../types';

const page = usePage<SharedProps>();
const grid = ref<HTMLElement | null>(null);
const wallEl = ref<HTMLElement | null>(null);
const tabRow = ref<HTMLElement | null>(null);
const box = reactive({ w: 0, h: 0 });
const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)');

const shown = computed(() => visible());
const modeBar = ref<InstanceType<typeof ModeBar> | null>(null);
const layout = computed(() => {
    if (!box.w || !box.h) return null;
    const n = shown.value.length;
    return wallGrid(n + 1, box.w, box.h, wall.ratio || 1.92, wall.mode ? n : n + 1);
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
const nav = computed(
    () =>
        wall.onWall &&
        !wall.focused &&
        !wall.maxed &&
        !wall.palette &&
        !wall.dragging &&
        !wall.confirm &&
        !wall.closeAsk,
);
const cur = computed(() => (nav.value ? cursorId() : null));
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

// NOTE: the tab row is hidden while a tile is maximized and the wall while Manage is open, and it can wrap while a
// drag shows the drop zone; keep the last size then. The sticky mode bar is zoomed, so its space comes from its
// rendered height and its margin scaled the same way.
function measure(): void {
    const el = wallEl.value;
    if (!el || !grid.value || wall.maxed || wall.dragging || !el.clientHeight) return;
    const bar = el.querySelector<HTMLElement>('.bcbar');
    const below = bar
        ? (bar.getBoundingClientRect().height * (bar.offsetHeight + parseFloat(getComputedStyle(bar).marginTop))) /
          bar.offsetHeight
        : 0;
    box.w = grid.value.clientWidth;
    box.h = el.clientHeight - grid.value.offsetTop - 16 - below;
}

const sizer = new ResizeObserver(measure);
watch(
    () => wall.mode,
    () => nextTick(() => flip(measure)),
);
watch(
    () => modeBar.value?.$el as Element | undefined,
    (el, old) => {
        if (old) sizer.unobserve(old);
        if (el) sizer.observe(el);
    },
    { flush: 'post' },
);

function outside(e: MouseEvent): void {
    if (wall.focused && !wall.maxed && !(e.target as Element).closest('.tile.foc, .toast')) focusSession(null);
}

function cell(id: string | null | undefined): HTMLElement | null {
    return id ? (grid.value?.querySelector<HTMLElement>(`[data-id="${id}"]`) ?? null) : null;
}

function onNav(e: KeyboardEvent): void {
    if (!nav.value || e.defaultPrevented || e.isComposing || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
    const target = e.target as HTMLElement;
    const at = cursorId();
    if (!at || target.closest('input, select, textarea, [contenteditable]')) return;
    if (e.key === 'Enter' && target === document.body) {
        e.preventDefault();
        cell(at)?.click();
        return;
    }
    if ((e.key === 'Delete' || e.key === 'Backspace') && at !== 'add' && !wall.mode) {
        e.preventDefault();
        wall.confirm = at;
        void nextTick(() => document.getElementById('tcf-yes')?.focus());
        return;
    }
    if (!e.key.startsWith('Arrow')) return;
    e.preventDefault();
    const list = cells();
    cell(list[neighbor(list.indexOf(at), list.length, layout.value?.cols ?? 2, e.key)])?.focus();
}

async function addShell(): Promise<void> {
    const row = await startSession(null, viewWorkspace());
    if (row) focusSession(row.id, true);
}

onMounted(() => {
    setAnimator(flip);
    document.addEventListener('mousedown', outside, true);
    document.addEventListener('keydown', onNav);
    if (wallEl.value) sizer.observe(wallEl.value);
    if (tabRow.value) sizer.observe(tabRow.value);
});

onBeforeUnmount(() => {
    document.removeEventListener('mousedown', outside, true);
    document.removeEventListener('keydown', onNav);
    sizer.disconnect();
});
</script>

<template>
    <div ref="wallEl" class="wall" :class="{ maxed: wall.maxed, drag: wall.dragging }">
        <div v-show="!wall.maxed" ref="tabRow" class="wtabs">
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
            <div v-else-if="workspace && missing" class="wact">
                <button type="button" @click="openWorkspace(workspace)">
                    <IconPlayerPlay class="ic" />
                    <template v-if="shown.length">Jalankan yang belum jalan ({{ missing }})</template>
                    <template v-else>Jalankan {{ workspace.name }}</template>
                </button>
            </div>
        </div>

        <div
            ref="grid"
            class="grid"
            :class="{ hasfoc: wall.focused && !wall.maxed, small: layout && layout.tile < 300 }"
            :style="{
                '--ratio': wall.ratio || undefined,
                gridTemplateColumns: layout ? `repeat(${layout.cols}, ${layout.tile}px)` : undefined,
            }"
            @dragover="overGrid"
            @drop="dropOnGrid"
        >
            <TerminalTile
                v-for="s in wall.sessions"
                :key="s.id"
                :class="{ cur: cur === s.id }"
                :session="s"
                :index="shown.indexOf(s)"
                :total="shown.length"
                :shown="inView(s)"
                :sf-mono="page.props.sf_mono"
                @focusin="wall.cursor = s.id"
            />
            <button
                v-show="!wall.maxed && !wall.mode"
                id="add-tile"
                type="button"
                class="addt"
                :class="{ cur: cur === 'add' }"
                data-id="add"
                :aria-label="`Sesi baru: shell ${where}`"
                @click="addShell"
                @focus="wall.cursor = 'add'"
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
        <ModeBar v-if="wall.mode && !wall.maxed" ref="modeBar" />
        <div id="drag-ghost" class="gchip" aria-hidden="true"><span class="tally" /><span /></div>
    </div>
</template>
