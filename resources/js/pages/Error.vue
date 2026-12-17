<script setup lang="ts">
defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <div class="flex min-h-screen items-center justify-center bg-[#12151c] px-6 text-[#e0e0e0]">
        <main class="flex items-center gap-4 text-[#8f98a3]">
            <span class="border-r border-[#222731] pr-4 text-lg font-medium text-[#e0e0e0]">{{ error.status }}</span>
            <p class="text-sm">{{ error.message }}</p>
        </main>
    </div>
</template>
