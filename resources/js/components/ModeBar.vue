<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { IconLock, IconSend, IconX } from '@tabler/icons-vue';
import { connections } from '../composables/useTerminal';
import { closeSessions, setMode, showToast, visible, wall } from '../composables/useWall';
import { statusOf } from '../lib/status';
import type { Session } from '../types';

const asking = ref(false);
const command = ref('');
const error = ref('');

const picked = computed(() => visible().filter((s) => wall.picked.has(s.id)));
const password = computed(() => picked.value.filter((s) => wall.runtime[s.id]?.password));
const targets = computed(() => (password.value.length ? password.value : picked.value));
const closeMode = computed(() => wall.mode === 'close');

watch(
    () => [wall.mode, wall.picked.size],
    () => (asking.value = false),
);
watch(
    () => password.value.length,
    (n, was) => {
        if (was && !n) command.value = '';
    },
);
watch(
    () => wall.mode,
    (mode) =>
        void nextTick(() =>
            document.querySelector<HTMLElement>(mode === 'broadcast' ? '#bc-input' : '.bcbar .qb')?.focus(),
        ),
    { immediate: true },
);

function idle(s: Session): boolean {
    const r = wall.runtime[s.id];
    return !!r && !s.stopped && r.alive && !r.password && r.phase === 'idle';
}

function pick(f: (s: Session) => boolean): void {
    wall.picked = new Set(
        visible()
            .filter(f)
            .map((s) => s.id),
    );
}

function ask(): void {
    asking.value = true;
    void nextTick(() => document.getElementById('cfm-yes')?.focus());
}

function cancel(): void {
    asking.value = false;
    void nextTick(() => document.getElementById('cls-btn')?.focus());
}

async function close(): Promise<void> {
    const ids = picked.value.map((s) => s.id);
    if (!ids.length) return;
    if (!(await closeSessions(ids))) return;
    setMode(null);
    await nextTick();
    if (!document.activeElement || document.activeElement === document.body)
        document.getElementById('add-tile')?.focus();
}

function send(): void {
    const text = command.value.trim();
    if (!picked.value.length) {
        error.value = 'Pilih minimal satu tile dulu.';
        return;
    }
    if (!text) {
        error.value = 'Tulis perintah dulu.';
        return;
    }
    const list = targets.value;
    let sent = 0;
    for (const s of list) {
        if (s.stopped || !wall.runtime[s.id]?.alive) continue;
        if (connections.get(s.id)?.send(command.value + '\r')) sent++;
    }
    command.value = '';
    if (!sent) showToast('Tidak ada sesi aktif yang dipilih.');
    else showToast(sent < list.length ? `Terkirim ke ${sent} dari ${list.length} sesi.` : `Terkirim ke ${sent} sesi.`);
}
</script>

<template>
    <div class="bcbar" role="region" :aria-label="closeMode ? 'Tutup sesi' : 'Broadcast'">
        <div class="qs">
            <strong role="status">{{
                closeMode
                    ? picked.length
                        ? `${picked.length} sesi akan ditutup`
                        : 'Centang tile yang mau ditutup'
                    : `${picked.length} dipilih`
            }}</strong>
            <span class="note">Pilih:</span>
            <button type="button" class="ghost qb" @click="pick(() => true)">Semua</button>
            <button
                type="button"
                class="ghost qb"
                @click="pick((s) => ['fail', 'done', 'exited'].includes(statusOf(s).kind))"
            >
                Gagal &amp; selesai
            </button>
            <button type="button" class="ghost qb" @click="pick(idle)">Idle</button>
            <button v-if="picked.length" type="button" class="ghost qb" @click="pick(() => false)">Kosongkan</button>
            <div v-if="closeMode" class="cls">
                <template v-if="asking">
                    <span id="cfm-q" class="warnc"
                        >Tutup {{ picked.length }} sesi? Proses di dalamnya ikut dihentikan.</span
                    >
                    <button
                        id="cfm-yes"
                        type="button"
                        class="dangerf"
                        aria-describedby="cfm-q"
                        @click="close"
                        @keydown.esc="cancel"
                    >
                        <IconX class="ic" />Ya, tutup
                    </button>
                    <button type="button" @click="cancel" @keydown.esc="cancel">Batal</button>
                </template>
                <template v-else>
                    <button id="cls-btn" type="button" class="danger" :disabled="!picked.length" @click="ask">
                        <IconX class="ic" />{{ picked.length ? `Tutup ${picked.length} sesi` : 'Tutup sesi' }}
                    </button>
                    <button type="button" @click="setMode(null)">Batal</button>
                </template>
            </div>
        </div>
        <template v-if="!closeMode">
            <label for="bc-input" class="bcl">{{
                password.length
                    ? `Password untuk ${password.map((s) => s.name).join(', ')}`
                    : `Kirim ke ${targets.length} sesi`
            }}</label>
            <input
                id="bc-input"
                v-model="command"
                :type="password.length ? 'password' : 'text'"
                :placeholder="password.length ? 'Password sudo' : 'git pull --rebase'"
                spellcheck="false"
                autocomplete="off"
                :aria-describedby="password.length ? 'bc-e bc-w' : 'bc-e'"
                @input="error = ''"
                @keydown.enter="send"
            />
            <span id="bc-e" class="ferr" role="alert">{{ error }}</span>
            <button type="button" class="pri" @click="send">
                <IconSend class="ic" />{{ password.length ? 'Kirim password' : 'Kirim' }}
            </button>
            <div v-if="password.length" class="warn">
                <IconLock class="ic" />
                <span id="bc-w"
                    >{{ password.map((s) => s.name).join(', ') }} sedang meminta password sudo. Yang Anda ketik hanya
                    dikirim ke sesi tersebut, sebagai password.</span
                >
            </div>
        </template>
    </div>
</template>
