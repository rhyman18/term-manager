<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { usePage } from '@inertiajs/vue3';
import {
    IconArrowsMaximize,
    IconArrowsMinimize,
    IconCheck,
    IconLayoutGrid,
    IconLock,
    IconPlayerStop,
    IconRefresh,
    IconX,
} from '@tabler/icons-vue';
import { dragEnd, dragStart, nudge, overTile } from '../composables/useDrag';
import { useTerminal } from '../composables/useTerminal';
import {
    askClose,
    closeSessions,
    focusSession,
    maximize,
    moveSession,
    restartSession,
    toggleFullscreen,
    togglePick,
    unmaximize,
    wall,
} from '../composables/useWall';
import { keys } from '../lib/hotkeys';
import { defaultSize } from '../lib/theme';
import { status } from '../lib/status';
import type { Session, SharedProps } from '../types';

const props = defineProps<{ session: Session; index: number; total: number; shown: boolean; sfMono: boolean }>();

const el = ref<HTMLElement | null>(null);
const scr = ref<HTMLElement | null>(null);
const host = ref<HTMLElement | null>(null);
const width = ref(0);
const focin = ref(false);
const page = usePage<SharedProps>();
const keywords = computed(() =>
    [page.props.shortcuts.find((s) => s.id === props.session.shortcut_id)?.keywords, page.props.settings.alert_keywords]
        .join(',')
        .split(',')
        .map((w) => w.trim().toLowerCase())
        .filter(Boolean),
);
const { term, fit, natural, state, opened, resizeTo, onHello } = useTerminal(
    () => props.session,
    host,
    props.sfMono,
    () => keywords.value,
);

const id = computed(() => props.session.id);
const focused = computed(() => wall.focused === id.value);
const maxed = computed(() => wall.maxed === id.value);
const confirming = computed(() => wall.confirm === id.value);
const picked = computed(() => wall.picked.has(id.value));
const st = computed(() => status(props.session, state));
const scale = computed(() => (natural.w ? width.value / natural.w : 0));
const lift = ref(0);
const hostStyle = computed(() =>
    maxed.value
        ? undefined
        : {
              width: natural.w + 'px',
              height: natural.h + 'px',
              transform: `scale(${scale.value}) translateY(${(lift.value * natural.h) / term.rows}px)`,
              opacity: scale.value ? 1 : 0,
          },
);

let liftFrame = 0;
function measureLift(): void {
    liftFrame = 0;
    const b = term.buffer.active;
    // NOTE: a full screen or an alternate-screen app (vim, less) already fills the tile, so only a short normal screen sinks to the bottom.
    if (b.type === 'alternate' || b.baseY > 0) {
        lift.value = 0;
        return;
    }
    let last = term.rows - 1;
    while (last > b.cursorY && !b.getLine(last)?.translateToString(true)) last--;
    lift.value = term.rows - 1 - last;
}
function queueLift(): void {
    if (!liftFrame) liftFrame = requestAnimationFrame(measureLift);
}
term.onRender(queueLift);
term.onResize(queueLift);
const label = computed(() => `${props.session.name}, ${st.value.text}, ${props.index + 1} dari ${props.total}`);
const workspaceId = computed({
    get: () => props.session.workspace_id ?? '',
    set: (v: number | '') => void moveSession(id.value, v === '' ? null : v),
});

let animTimer = 0;
let fitTimer = 0;
const observer = new ResizeObserver(() => {
    width.value = scr.value?.clientWidth ?? 0;
    if (maxed.value) {
        clearTimeout(fitTimer);
        fitTimer = window.setTimeout(fitNow, 80);
    }
});

function fitNow(): void {
    const dims = fit.proposeDimensions();
    if (dims && dims.cols > 1 && dims.rows > 1) resizeTo(dims.cols, dims.rows);
}

function wantedSize(): void {
    if (!state.alive) return;
    if (maxed.value) fitNow();
    else resizeTo(defaultSize.cols, defaultSize.rows);
}

onHello(wantedSize);

watch(
    () => [natural.w, natural.h],
    ([w, h]) => {
        if (!wall.ratio && w && h && term.cols === defaultSize.cols && term.rows === defaultSize.rows) {
            wall.ratio = w / h;
        }
    },
);

watch(
    [focused, opened],
    ([on, open]) => {
        if (!open) return;
        term.options.cursorBlink = on;
        if (on) term.focus();
        else term.blur();
    },
    { immediate: true },
);

watch(
    () => wall.focusAnim,
    () => {
        if (!focused.value || maxed.value) return;
        focin.value = false;
        void nextTick(() => {
            focin.value = true;
            clearTimeout(animTimer);
            animTimer = window.setTimeout(() => (focin.value = false), 4300);
        });
    },
    { immediate: true },
);

watch(maxed, async (on) => {
    term.textarea?.setAttribute('tabindex', on ? '0' : '-1');
    await nextTick();
    wantedSize();
    if (on || focused.value) term.focus();
    else el.value?.focus();
});

onMounted(() => {
    if (scr.value) observer.observe(scr.value);
});

onBeforeUnmount(() => {
    observer.disconnect();
    cancelAnimationFrame(liftFrame);
    clearTimeout(animTimer);
    clearTimeout(fitTimer);
});

function onClick(): void {
    if (maxed.value) return;
    if (wall.mode) {
        togglePick(id.value);
        return;
    }
    if (!focused.value) focusSession(id.value, true);
    else term.focus();
}

function onDblClick(e: MouseEvent): void {
    if (maxed.value || wall.mode || (e.target as HTMLElement).closest('button, .tcf, .stopped')) return;
    maximize(id.value);
}

function onKey(e: KeyboardEvent): void {
    if (e.target !== el.value || e.metaKey || e.ctrlKey) return;
    if (e.altKey && !wall.mode && !maxed.value && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
        e.preventDefault();
        void nudge(id.value, e.key === 'ArrowLeft' ? -1 : 1);
        return;
    }
    if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        onClick();
    }
}

function onDragStart(e: DragEvent): void {
    if (wall.mode || maxed.value) e.preventDefault();
    else dragStart(e, props.session);
}

function cancelClose(): void {
    wall.confirm = null;
    if (focused.value) term.focus();
    else el.value?.focus();
}
</script>

<template>
    <div
        ref="el"
        v-show="shown || maxed"
        class="tile"
        :class="{
            foc: focused,
            focin: focin && focused && !maxed,
            maxed,
            sel: picked,
            ph: wall.dragging === session.id,
        }"
        :data-id="session.id"
        :data-name="session.name"
        :draggable="!wall.mode && !maxed && !confirming"
        tabindex="0"
        role="button"
        :aria-pressed="wall.mode ? picked : undefined"
        :aria-label="label"
        :aria-keyshortcuts="wall.mode ? undefined : maxed ? keys.tileAria.split(' ')[0] : keys.tileAria"
        :aria-description="
            wall.mode
                ? 'Panah pindah sesi, Enter atau klik untuk mencentang.'
                : maxed
                  ? `${keys.maximize} atau Esc kembali ke dinding, ${keys.close} menutup sesi.`
                  : `Panah pindah sesi, Enter untuk mengetik ke sesi ini, Esc kembali ke navigasi (dua kali bila program sedang berjalan), ${keys.close} menutup sesi. ${keys.maximize} atau klik dua kali memperbesar. ${keys.nudge} menggeser posisi, atau seret ke tab workspace lain.`
        "
        @click="onClick"
        @dragstart="onDragStart"
        @dragover="overTile($event, session.id)"
        @dragend="dragEnd"
        @dblclick="onDblClick"
        @keydown="onKey"
    >
        <div v-if="maxed" class="bar">
            <button type="button" @click.stop="unmaximize()">
                <IconLayoutGrid class="ic" />Dinding <span class="kbd">{{ keys.maximize }}</span>
            </button>
            <span class="title">{{ session.name }}</span>
            <span class="mono note">{{ session.cwd }}</span>
            <span class="badge" :style="st.color ? { background: st.color + '22', color: st.color } : undefined">{{
                st.text
            }}</span>
            <select v-model="workspaceId" aria-label="Workspace sesi ini" @click.stop>
                <option value="">Tanpa workspace</option>
                <option v-for="w in wall.workspaces" :key="w.id" :value="w.id">{{ w.name }}</option>
            </select>
            <span v-if="state.password" class="note"><IconLock class="ic" /> Ketikan tidak dicatat atau disimpan</span>
            <span class="spacer" />
            <button type="button" @click.stop="restartSession(session.id)"><IconRefresh class="ic" />Restart</button>
            <button type="button" @click.stop="askClose(session.id)">
                <IconPlayerStop class="ic" />Tutup <span class="kbd">{{ keys.close }}</span>
            </button>
            <button type="button" @click.stop="toggleFullscreen()">
                <component :is="wall.fullscreen ? IconArrowsMinimize : IconArrowsMaximize" class="ic" />
                {{ wall.fullscreen ? 'Keluar layar penuh' : 'Layar penuh' }}
            </button>
        </div>
        <div ref="scr" class="scr"><div ref="host" class="host" :style="hostStyle" /></div>
        <div v-if="!maxed" class="umd">
            <div class="tally" :style="st.color ? { background: st.color } : undefined" />
            <span class="nm" :title="state.title || undefined">{{ session.name }}</span>
            <span class="st" :style="st.color ? { color: st.color } : undefined">{{ st.text }}</span>
        </div>
        <span v-if="wall.mode && !maxed" class="pick" aria-hidden="true"><IconCheck class="ic" /></span>
        <div v-if="!maxed && !wall.mode" class="tact">
            <button
                type="button"
                :aria-label="`Perbesar ${session.name}`"
                :title="`Perbesar (klik 2× atau ${keys.maximize})`"
                @click.stop="maximize(session.id)"
            >
                <IconArrowsMaximize class="ic" />
            </button>
            <button
                type="button"
                class="tx"
                :aria-label="`Tutup ${session.name}`"
                :title="`Tutup sesi (${keys.close})`"
                @click.stop="askClose(session.id)"
            >
                <IconX class="ic" />
            </button>
        </div>
        <span class="fhint" aria-hidden="true"
            >Mengetik ke sesi ini · klik 2× atau {{ keys.maximize }} untuk perbesar · Esc untuk navigasi</span
        >
        <div v-if="confirming" class="tcf" tabindex="-1" @click.stop @dblclick.stop @keydown.esc.stop="cancelClose">
            <strong id="tcf-t">Tutup “{{ session.name }}”?</strong>
            <span id="tcf-q">Proses di dalamnya ikut dihentikan.</span>
            <div class="tcr">
                <button
                    id="tcf-yes"
                    type="button"
                    class="dangerf"
                    aria-describedby="tcf-t tcf-q"
                    @click="closeSessions([session.id], `“${session.name}”`)"
                >
                    <IconX class="ic" />Ya, tutup
                </button>
                <button type="button" @click="cancelClose">Batal</button>
            </div>
        </div>
        <div v-if="session.stopped && !confirming" class="stopped" @click.stop @dblclick.stop>
            <strong>Berhenti</strong>
            <span>Server dimulai ulang. Isi terminal sebelumnya tidak ikut kembali.</span>
            <div class="tcr">
                <button type="button" @click="restartSession(session.id)"><IconRefresh class="ic" />Mulai lagi</button>
            </div>
        </div>
    </div>
</template>
