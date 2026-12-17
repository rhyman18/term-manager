<script setup lang="ts">
import { computed } from 'vue';
import { IconAlertTriangle, IconBroadcast, IconCircleX, IconSearch, IconSquareX } from '@tabler/icons-vue';
import { reveal, toggleMode, wall } from '../composables/useWall';
import { keys } from '../lib/hotkeys';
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
        <button type="button" class="search" aria-haspopup="dialog" @click="wall.palette = true">
            <IconSearch class="ic" /><span class="sl">Cari sesi, shortcut, workspace, atau aksi</span
            ><span class="kbd">{{ keys.palette }}</span>
        </button>
        <button
            type="button"
            :class="{ on: wall.mode === 'broadcast' }"
            :aria-pressed="wall.mode === 'broadcast'"
            :title="`Broadcast (${keys.broadcast})`"
            @click="toggleMode('broadcast')"
        >
            <IconBroadcast class="ic" />{{ wall.mode === 'broadcast' ? 'Selesai broadcast' : 'Broadcast' }}
        </button>
        <button
            type="button"
            :class="{ on: wall.mode === 'close' }"
            :aria-pressed="wall.mode === 'close'"
            @click="toggleMode('close')"
        >
            <IconSquareX class="ic" />{{ wall.mode === 'close' ? 'Batal tutup' : 'Tutup sesi' }}
        </button>
    </header>
</template>
