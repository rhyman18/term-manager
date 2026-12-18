<script setup lang="ts">
import { reactive, ref } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import { showToast, wall } from '../../composables/useWall';
import { api, ApiError, errorText } from '../../lib/api';
import { isMac, keys } from '../../lib/hotkeys';
import type { Settings, SharedProps } from '../../types';

const page = usePage<SharedProps>();
const form = reactive({
    sidebar_workspaces: page.props.settings.sidebar_workspaces,
    sidebar_shortcuts: page.props.settings.sidebar_shortcuts,
    alert_keywords: page.props.settings.alert_keywords,
});
const errors = ref<Record<string, string>>({});
const saving = ref(false);
const permission = ref(typeof Notification === 'undefined' ? 'unsupported' : Notification.permission);

async function put(body: Partial<Settings>): Promise<boolean> {
    try {
        await api('PUT', '/settings', body);
        router.reload({ only: ['settings'] });
        return true;
    } catch (err) {
        if (err instanceof ApiError) {
            errors.value = Object.fromEntries(Object.entries(err.errors).map(([k, v]) => [k, v[0] ?? '']));
        } else {
            showToast(errorText(err));
        }
        return false;
    }
}

async function save(): Promise<void> {
    errors.value = {};
    saving.value = true;
    if (await put({ ...form })) showToast('Pengaturan disimpan.');
    saving.value = false;
}

async function toggleNotifications(on: boolean): Promise<void> {
    if (on && permission.value !== 'granted' && permission.value !== 'unsupported') {
        permission.value = await Notification.requestPermission();
    }
    await put({ notifications: on && permission.value === 'granted' });
}
</script>

<template>
    <div class="set">
        <form novalidate @submit.prevent="save">
            <section aria-labelledby="set-side">
                <h2 id="set-side">Sidebar</h2>
                <div class="fld">
                    <label for="set-ws">Workspace yang tampil</label>
                    <input
                        id="set-ws"
                        v-model.number="form.sidebar_workspaces"
                        class="num"
                        type="number"
                        min="1"
                        max="30"
                        :aria-invalid="!!errors.sidebar_workspaces"
                        aria-describedby="set-ws-e"
                    />
                    <span id="set-ws-e" class="ferr">{{ errors.sidebar_workspaces }}</span>
                </div>
                <div class="fld">
                    <label for="set-sc">Shortcut yang tampil</label>
                    <input
                        id="set-sc"
                        v-model.number="form.sidebar_shortcuts"
                        class="num"
                        type="number"
                        min="1"
                        max="30"
                        :aria-invalid="!!errors.sidebar_shortcuts"
                        aria-describedby="set-sc-h set-sc-e"
                    />
                    <span id="set-sc-h" class="hint">Favorit dulu, sisanya diisi yang terakhir dipakai.</span>
                    <span id="set-sc-e" class="ferr">{{ errors.sidebar_shortcuts }}</span>
                </div>
            </section>
            <section aria-labelledby="set-alert" style="margin-top: 20px">
                <h2 id="set-alert">Alert</h2>
                <div class="fld">
                    <label for="set-kw">Kata kunci untuk semua sesi</label>
                    <input
                        id="set-kw"
                        v-model="form.alert_keywords"
                        maxlength="512"
                        autocomplete="off"
                        placeholder="error, panic, EADDRINUSE"
                        :aria-invalid="!!errors.alert_keywords"
                        aria-describedby="set-kw-h set-kw-e"
                    />
                    <span id="set-kw-h" class="hint">Pisahkan dengan koma. Ditambah kata kunci per shortcut.</span>
                    <span id="set-kw-e" class="ferr">{{ errors.alert_keywords }}</span>
                </div>
                <div>
                    <button type="submit" class="pri" :disabled="saving">{{ saving ? 'Menyimpan…' : 'Simpan' }}</button>
                </div>
            </section>
        </form>
        <section aria-labelledby="set-notif">
            <h2 id="set-notif">Notifikasi</h2>
            <label class="chk">
                <input
                    type="checkbox"
                    :checked="page.props.settings.notifications"
                    :disabled="permission === 'unsupported' || permission === 'denied'"
                    @change="toggleNotifications(($event.target as HTMLInputElement).checked)"
                />
                Beri tahu saat sesi yang tidak sedang dilihat gagal, selesai, atau minta password
            </label>
            <p v-if="permission === 'denied'" class="note">
                Izin notifikasi ditolak browser. Ubah lewat pengaturan situs di browser.
            </p>
            <p v-else-if="permission === 'unsupported'" class="note">Browser ini tidak mendukung notifikasi.</p>
        </section>
        <section v-if="!isMac" aria-labelledby="set-app">
            <h2 id="set-app">Aplikasi</h2>
            <p class="note">
                Di tab browser biasa, Ctrl+W, Ctrl+T dan Ctrl+N dipakai browser dan tidak sampai ke terminal. Install
                Term Manager sebagai aplikasi agar semua tombol itu sampai ke sesi.
            </p>
            <div v-if="wall.install">
                <button type="button" class="pri" @click="wall.install?.prompt()">Install aplikasi</button>
            </div>
        </section>
        <section aria-labelledby="set-about">
            <h2 id="set-about">Tentang</h2>
            <dl class="kv">
                <dt>Alamat</dt>
                <dd class="mono">{{ page.props.host }}</dd>
                <dt>Login</dt>
                <dd>
                    Buka alamat ini lalu pilih Buka link masuk: link terbuka di browser utama. Untuk browser lain,
                    jalankan <code>./term-manager token</code>.
                </dd>
                <dt>Palette</dt>
                <dd>{{ keys.palette }}</dd>
            </dl>
        </section>
    </div>
</template>
