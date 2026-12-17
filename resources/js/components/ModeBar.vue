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

const picked = computed(() => wall.sessions.filter((s) => wall.picked.has(s.id)));
const password = computed(() => picked.value.filter((s) => wall.runtime[s.id]?.password));
const closeMode = computed(() => wall.mode === 'close');

watch(
    () => [wall.mode, wall.picked.size],
    () => (asking.value = false),
);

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
    if (await closeSessions(ids)) setMode(null);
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
    let sent = 0;
    for (const s of picked.value) {
        const c = connections.get(s.id);
        if (!c || s.stopped || !wall.runtime[s.id]?.alive) continue;
        c.send(command.value + '\r');
        sent++;
    }
    command.value = '';
    showToast(sent ? `Terkirim ke ${sent} sesi.` : 'Tidak ada sesi aktif yang dipilih.');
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
            <button type="button" class="ghost qb" @click="pick((s) => statusOf(s).kind === 'idle')">Idle</button>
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
            <label for="bc-input" class="bcl">Kirim ke {{ picked.length }} sesi</label>
            <input
                id="bc-input"
                v-model="command"
                :type="password.length ? 'password' : 'text'"
                placeholder="git pull --rebase"
                spellcheck="false"
                autocomplete="off"
                aria-describedby="bc-e"
                @input="error = ''"
                @keydown.enter="send"
            />
            <span id="bc-e" class="ferr">{{ error }}</span>
            <button type="button" class="on" @click="send"><IconSend class="ic" />Kirim</button>
            <div v-if="password.length" class="warn">
                <IconLock class="ic" />
                <span
                    >{{ password.map((s) => s.name).join(', ') }} sedang meminta password sudo. Yang Anda ketik akan
                    terkirim sebagai password.</span
                >
            </div>
        </template>
    </div>
</template>
