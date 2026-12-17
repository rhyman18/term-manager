<script setup lang="ts">
import { computed } from 'vue';
import { IconAlertTriangle, IconCircleX } from '@tabler/icons-vue';
import { reveal, wall } from '../composables/useWall';
import { statusOf } from '../lib/status';

const failed = computed(() => wall.sessions.filter((s) => statusOf(s).kind === 'fail'));
const attention = computed(() => wall.sessions.filter((s) => ['password', 'alert'].includes(statusOf(s).kind)));
</script>

<template>
    <header class="top">
        <span class="count num">{{ wall.sessions.length }} sesi</span>
        <button v-if="failed.length" type="button" class="chip fail" @click="reveal(failed[0])">
            <IconCircleX class="ic" />{{ failed.length }} gagal
        </button>
        <button v-if="attention.length" type="button" class="chip warn" @click="reveal(attention[0])">
            <IconAlertTriangle class="ic" />{{ attention.length }} perlu perhatian
        </button>
    </header>
</template>
