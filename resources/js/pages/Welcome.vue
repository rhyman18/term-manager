<script setup lang="ts">
defineProps<{ laravelVersion: string }>();
</script>

<template>
    <main class="flex min-h-screen items-center justify-center bg-[#12151c] text-sm text-[#e0e0e0]">
        Term Manager · Laravel for Go {{ laravelVersion }}
    </main>
</template>
