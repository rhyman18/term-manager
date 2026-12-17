<script setup lang="ts">
import { IconX } from '@tabler/icons-vue';
import { wall } from '../composables/useWall';

function run(): void {
    const action = wall.toast?.action;
    wall.toast = null;
    action?.run();
}
</script>

<template>
    <div class="toast" role="status" :hidden="!wall.toast">
        <template v-if="wall.toast">
            <span>{{ wall.toast.message }}</span>
            <button v-if="wall.toast.action" type="button" class="pri" @click="run">
                {{ wall.toast.action.label }}
            </button>
            <button type="button" class="ghost" aria-label="Tutup pemberitahuan" @click="wall.toast = null">
                <IconX class="ic" />
            </button>
        </template>
    </div>
</template>
