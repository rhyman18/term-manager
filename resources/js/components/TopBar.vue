<script setup lang="ts">
import { computed } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import { IconAlertTriangle, IconCircleX } from '@tabler/icons-vue';
import { maximize, wall } from '../composables/useWall';
import { statusOf } from '../lib/status';
import type { Session } from '../types';

const page = usePage();
const failed = computed(() => wall.sessions.filter((s) => statusOf(s).kind === 'fail'));
const attention = computed(() => wall.sessions.filter((s) => statusOf(s).kind === 'password'));

function open(s: Session): void {
    if (page.component !== 'Dashboard') {
        router.visit('/?ws=' + (s.workspace_id ?? 'none'), { onSuccess: () => maximize(s.id) });
        return;
    }
    maximize(s.id);
}
</script>

<template>
    <header class="top">
        <span class="count num">{{ wall.sessions.length }} sesi</span>
        <button v-if="failed.length" type="button" class="chip fail" @click="open(failed[0])">
            <IconCircleX class="ic" />{{ failed.length }} gagal
        </button>
        <button v-if="attention.length" type="button" class="chip warn" @click="open(attention[0])">
            <IconAlertTriangle class="ic" />{{ attention.length }} perlu perhatian
        </button>
    </header>
</template>
