<script setup lang="ts">
import { ref, watch } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import { IconPlus } from '@tabler/icons-vue';
import SettingsTab from '../components/manage/SettingsTab.vue';
import ShortcutsTab from '../components/manage/ShortcutsTab.vue';
import TrashTab from '../components/manage/TrashTab.vue';
import WorkspacesTab from '../components/manage/WorkspacesTab.vue';
import { wall } from '../composables/useWall';
import type { Group, SharedProps, Trash } from '../types';

const props = defineProps<{ tab: string; groups: Group[]; trash: Trash }>();
const page = usePage<SharedProps>();
const tab = ref(props.tab);

watch(
    () => props.tab,
    (t) => (tab.value = t),
);

function show(t: string): void {
    tab.value = t;
    router.replace({ url: '/manage?tab=' + t, preserveState: true, preserveScroll: true });
}

function newShortcut(): void {
    show('shortcuts');
    wall.newShortcut = true;
}

function trashCount(): number {
    return props.trash.shortcuts.length + props.trash.groups.length + props.trash.workspaces.length;
}

function onKey(e: KeyboardEvent): void {
    const tabs = ['shortcuts', 'workspaces', 'trash', 'settings'];
    const i = tabs.indexOf(tab.value);
    const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
    if (!step) return;
    e.preventDefault();
    const next = tabs[(i + step + tabs.length) % tabs.length];
    show(next);
    document.getElementById('mt-' + next)?.focus();
}
</script>

<template>
    <div class="mgr">
        <header class="mhd">
            <h1>Manage</h1>
            <div class="tabs" role="tablist" aria-label="Bagian Manage" @keydown="onKey">
                <button
                    v-for="t in [
                        { key: 'shortcuts', label: 'Shortcut', n: page.props.shortcuts.length },
                        { key: 'workspaces', label: 'Workspace', n: page.props.workspaces.length },
                        { key: 'trash', label: 'Sampah', n: trashCount() },
                        { key: 'settings', label: 'Pengaturan', n: null },
                    ]"
                    :id="'mt-' + t.key"
                    :key="t.key"
                    type="button"
                    class="tab"
                    role="tab"
                    :aria-selected="tab === t.key"
                    :aria-controls="'mp-' + t.key"
                    :tabindex="tab === t.key ? 0 : -1"
                    @click="show(t.key)"
                >
                    {{ t.label }}<span v-if="t.n !== null" class="n">{{ t.n }}</span>
                </button>
            </div>
            <button v-if="tab === 'shortcuts'" type="button" class="pri" @click="newShortcut">
                <IconPlus class="ic" />Shortcut baru
            </button>
        </header>
        <ShortcutsTab
            v-if="tab === 'shortcuts'"
            id="mp-shortcuts"
            role="tabpanel"
            aria-labelledby="mt-shortcuts"
            :groups="groups"
        />
        <WorkspacesTab
            v-else-if="tab === 'workspaces'"
            id="mp-workspaces"
            role="tabpanel"
            aria-labelledby="mt-workspaces"
        />
        <TrashTab v-else-if="tab === 'trash'" id="mp-trash" role="tabpanel" aria-labelledby="mt-trash" :trash="trash" />
        <SettingsTab v-else id="mp-settings" role="tabpanel" aria-labelledby="mt-settings" />
    </div>
</template>
