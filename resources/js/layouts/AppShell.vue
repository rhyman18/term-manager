<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, watch, watchEffect } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import Sidebar from '../components/Sidebar.vue';
import Toast from '../components/Toast.vue';
import TopBar from '../components/TopBar.vue';
import Wall from '../components/Wall.vue';
import {
    focusSession,
    keyboard,
    maximize,
    parseView,
    setView,
    syncSessions,
    toggleFullscreen,
    unmaximize,
    visible,
    wall,
    wallTabs,
} from '../composables/useWall';
import { hotkey } from '../lib/hotkeys';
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
        if (view !== undefined) wall.view = parseView(view);
    },
    { immediate: true },
);

function tile(id: string): HTMLElement | null {
    return document.querySelector<HTMLElement>(`.tile[data-id="${id}"]`);
}

function onKey(e: KeyboardEvent): void {
    const key = hotkey(e);
    if (!key) return;

    switch (key.action) {
        case 'focus': {
            const s = visible()[key.n - 1];
            if (!s) return;
            e.preventDefault();
            if (!onWall.value) router.visit(`/?ws=${wall.view}`, { onSuccess: () => focusSession(s.id, true) });
            else if (wall.maxed) maximize(s.id);
            else focusSession(s.id, true);
            return;
        }
        case 'unfocus': {
            const id = wall.focused;
            if (!id || wall.maxed) return;
            e.preventDefault();
            focusSession(null);
            tile(id)?.focus();
            return;
        }
        case 'tab': {
            if (!onWall.value || wall.maxed) return;
            const tabs = wallTabs().map((t) => t.key);
            const i = tabs.indexOf(wall.view);
            e.preventDefault();
            setView(tabs[(i + key.step + tabs.length) % tabs.length]);
            return;
        }
        case 'maximize': {
            if (wall.maxed) {
                e.preventDefault();
                const id = wall.maxed;
                void unmaximize().then(() => focusSession(id));
            } else if (wall.focused && onWall.value) {
                e.preventDefault();
                maximize(wall.focused);
            }
            return;
        }
        case 'fullscreen': {
            if (!onWall.value) return;
            if (!wall.maxed && wall.focused) maximize(wall.focused);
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

onMounted(() => {
    document.addEventListener('keydown', onKey);
    document.addEventListener('fullscreenchange', onFullscreen);
});

onBeforeUnmount(() => {
    document.removeEventListener('keydown', onKey);
    document.removeEventListener('fullscreenchange', onFullscreen);
});
</script>

<template>
    <div class="app">
        <Sidebar />
        <TopBar />
        <main class="main">
            <Wall v-show="onWall" />
            <slot />
        </main>
        <Toast />
    </div>
</template>
