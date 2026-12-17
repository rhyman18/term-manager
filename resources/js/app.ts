import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import AppShell from './layouts/AppShell.vue';

void createInertiaApp({
    layout: (name) => (name === 'Error' ? undefined : AppShell),
    progress: {
        color: '#67b5ed',
    },
});
