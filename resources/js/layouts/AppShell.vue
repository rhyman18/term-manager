<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, watch, watchEffect } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import Sidebar from '../components/Sidebar.vue';
import Palette from '../components/Palette.vue';
import Toast from '../components/Toast.vue';
import TopBar from '../components/TopBar.vue';
import Wall from '../components/Wall.vue';
import {
    askClose,
    cursorId,
    focusSession,
    keyboard,
    maximize,
    parseView,
    setMode,
    setView,
    syncSessions,
    toggleMode,
    toggleFullscreen,
    trackActive,
    unmaximize,
    visible,
    wall,
    wallTabs,
    type InstallPrompt,
} from '../composables/useWall';
import { hotkey, isMac } from '../lib/hotkeys';
import { statusOf } from '../lib/status';
import type { SharedProps } from '../types';

const page = usePage<SharedProps & { view?: string }>();
const onWall = computed(() => page.component === 'Dashboard');

watch(
    () => page.props.sessions,
    (list) => syncSessions(list ?? []),
    { immediate: true },
);
watch(
    () => page.props.workspaces,
    (list) => (wall.workspaces = list ?? []),
    { immediate: true },
);
watchEffect(() => {
    wall.onWall = onWall.value;
    wall.notify = !!page.props.settings?.notifications;
    const n = wall.sessions.filter((s) => statusOf(s).color).length;
    document.title = (n ? `(${n}) ` : '') + (page.props.name || 'Term Manager');
});
watch(
    () => (onWall.value ? page.props.view : undefined),
    (view) => {
        if (view === undefined) return;
        const next = parseView(view);
        if (next === wall.view) return;
        wall.view = next;
        wall.picked.clear();
        wall.focused = null;
        wall.confirm = null;
        wall.maxed = null;
    },
    { immediate: true },
);
watch(onWall, (on) => {
    if (!on && wall.mode) setMode(null);
});
watch(
    () => wall.maxed,
    () => {
        if (document.fullscreenElement) void document.exitFullscreen().catch(() => {});
    },
);

function target(): string | null {
    return wall.focused ?? (wall.mode || wall.closeAsk ? null : cursorId());
}

function onKey(e: KeyboardEvent): void {
    if (
        e.key === 'Escape' &&
        wall.maxed &&
        !wall.palette &&
        !e.defaultPrevented &&
        !e.repeat &&
        !(e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) &&
        !(e.target as Element).closest('input, select, textarea, [contenteditable], .tcf')
    ) {
        e.preventDefault();
        void unmaximize();
        return;
    }
    const key = hotkey(e);
    if (!key || (wall.palette && key.action !== 'palette')) return;

    switch (key.action) {
        case 'broadcast': {
            e.preventDefault();
            toggleMode('broadcast');
            return;
        }
        case 'palette': {
            e.preventDefault();
            wall.palette = !wall.palette;
            return;
        }
        case 'focus': {
            const s = visible()[key.n - 1];
            if (!s) return;
            e.preventDefault();
            if (!onWall.value) router.visit(`/?ws=${wall.view}`, { onSuccess: () => focusSession(s.id, true) });
            else if (wall.maxed) maximize(s.id);
            else focusSession(s.id, true);
            return;
        }
        case 'close': {
            // NOTE: ⌘X is Cut on macOS; text fields keep it.
            if ((e.target as Element).closest('input, select, textarea:not(.xterm-helper-textarea), [contenteditable]'))
                return;
            const id = wall.maxed ?? target();
            if (!onWall.value || !id || id === 'add' || wall.confirm) return;
            e.preventDefault();
            askClose(id);
            return;
        }
        case 'tab': {
            if (!onWall.value || wall.maxed || e.target instanceof HTMLInputElement) return;
            const tabs = wallTabs().map((t) => t.key);
            const i = tabs.indexOf(wall.view);
            e.preventDefault();
            setView(tabs[(i + key.step + tabs.length) % tabs.length]);
            return;
        }
        case 'maximize': {
            const id = target();
            if (wall.maxed) {
                e.preventDefault();
                void unmaximize();
            } else if (id && onWall.value) {
                e.preventDefault();
                maximize(id);
            }
            return;
        }
        case 'fullscreen': {
            if (!onWall.value) return;
            const id = target();
            if (!wall.maxed && id) maximize(id);
            if (!wall.maxed) return;
            e.preventDefault();
            void nextTick(toggleFullscreen);
            return;
        }
    }
}

function onFullscreen(): void {
    wall.fullscreen = !!document.fullscreenElement;
    if (!wall.fullscreen) keyboard()?.unlock();
}

function onInstallable(e: Event): void {
    e.preventDefault();
    wall.install = e as InstallPrompt;
}

function onInstalled(): void {
    wall.install = null;
}

// NOTE: outside an installed app, Chrome and Firefox on Linux/Windows keep Ctrl+W for closing the tab; ask before leaving while typing in a session.
function onLeave(e: BeforeUnloadEvent): void {
    if (!isMac && wall.focused && !matchMedia('(display-mode: standalone)').matches) e.preventDefault();
}

onMounted(() => {
    trackActive();
    document.addEventListener('visibilitychange', trackActive);
    window.addEventListener('focus', trackActive);
    window.addEventListener('blur', trackActive);
    document.addEventListener('keydown', onKey);
    document.addEventListener('fullscreenchange', onFullscreen);
    window.addEventListener('beforeinstallprompt', onInstallable);
    window.addEventListener('appinstalled', onInstalled);
    window.addEventListener('beforeunload', onLeave);
});

onBeforeUnmount(() => {
    document.removeEventListener('visibilitychange', trackActive);
    window.removeEventListener('focus', trackActive);
    window.removeEventListener('blur', trackActive);
    document.removeEventListener('keydown', onKey);
    document.removeEventListener('fullscreenchange', onFullscreen);
    window.removeEventListener('beforeinstallprompt', onInstallable);
    window.removeEventListener('appinstalled', onInstalled);
    window.removeEventListener('beforeunload', onLeave);
});
</script>

<template>
    <div class="app" :class="{ bc: wall.mode, cx: wall.mode === 'close' }">
        <Sidebar />
        <TopBar />
        <main class="main">
            <Wall v-show="onWall" />
            <slot />
        </main>
        <Toast />
        <Palette />
    </div>
</template>
