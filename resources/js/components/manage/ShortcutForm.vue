<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { IconX } from '@tabler/icons-vue';
import { api, ApiError, errorText } from '../../lib/api';
import type { Group, Shortcut } from '../../types';

const props = defineProps<{ shortcut: Shortcut | null; groups: Group[]; groupId: number | null }>();
const emit = defineEmits<{ close: []; saved: [shortcut: Shortcut] }>();

const form = reactive({
    name: props.shortcut?.name ?? '',
    command: props.shortcut?.command ?? '',
    cwd: props.shortcut?.cwd ?? '',
    group_id: props.shortcut ? props.shortcut.group_id : props.groupId,
    env: Object.entries(props.shortcut?.env ?? {})
        .map(([k, v]) => `${k}=${v}`)
        .join('\n'),
    keywords: props.shortcut?.keywords ?? '',
    favorite: props.shortcut?.favorite ?? false,
});
const errors = ref<Record<string, string>>({});
const saving = ref(false);
const nameInput = ref<HTMLInputElement | null>(null);

function parseEnv(text: string): Record<string, string> | string {
    const env: Record<string, string> = {};
    const lines = text.split('\n');
    for (let i = 0; i < lines.length; i++) {
        const line = lines[i].trim();
        if (!line) continue;
        const eq = line.indexOf('=');
        if (eq < 1) return `Baris ${i + 1}: pakai format NAMA=nilai.`;
        env[line.slice(0, eq).trim()] = line.slice(eq + 1);
    }

    return env;
}

async function submit(): Promise<void> {
    const env = parseEnv(form.env);
    errors.value = typeof env === 'string' ? { env } : {};
    if (!form.name.trim()) errors.value.name = 'Nama wajib diisi.';
    if (Object.keys(errors.value).length) {
        focusInvalid();
        return;
    }

    saving.value = true;
    try {
        const body = { ...form, env };
        const saved = props.shortcut
            ? await api<Shortcut>('PUT', `/shortcuts/${props.shortcut.id}`, body)
            : await api<Shortcut>('POST', '/shortcuts', body);
        emit('saved', saved);
    } catch (err) {
        if (err instanceof ApiError && Object.keys(err.errors).length) {
            errors.value = Object.fromEntries(
                Object.entries(err.errors).map(([k, v]) => [k.startsWith('env') ? 'env' : k, v[0] ?? '']),
            );
        } else {
            errors.value = { name: errorText(err) };
        }
        focusInvalid();
    } finally {
        saving.value = false;
    }
}

function focusInvalid(): void {
    void nextTick(() => document.querySelector<HTMLElement>('.side [aria-invalid="true"]')?.focus());
}

const opener = document.activeElement as HTMLElement | null;
onMounted(() => nameInput.value?.focus());
onBeforeUnmount(() => {
    if (opener?.isConnected) opener.focus();
});
</script>

<template>
    <aside class="side" aria-labelledby="sf-title">
        <div class="shd">
            <h2 id="sf-title">{{ shortcut ? 'Edit shortcut' : 'Shortcut baru' }}</h2>
            <button type="button" class="ghost" aria-label="Tutup panel" @click="emit('close')">
                <IconX class="ic" />
            </button>
        </div>
        <form novalidate @submit.prevent="submit" @keydown.esc="emit('close')">
            <div class="fbody">
                <div class="fld">
                    <label for="sf-name">Nama</label>
                    <input
                        id="sf-name"
                        ref="nameInput"
                        v-model="form.name"
                        maxlength="80"
                        autocomplete="off"
                        :aria-invalid="!!errors.name"
                        aria-describedby="sf-name-e"
                    />
                    <span id="sf-name-e" class="ferr">{{ errors.name }}</span>
                </div>
                <div class="fld">
                    <label for="sf-cmd">Command</label>
                    <textarea
                        id="sf-cmd"
                        v-model="form.command"
                        class="mono"
                        rows="3"
                        maxlength="4096"
                        spellcheck="false"
                        placeholder="npm run dev"
                        :aria-invalid="!!errors.command"
                        aria-describedby="sf-cmd-h sf-cmd-e"
                    />
                    <span id="sf-cmd-h" class="hint">Diketik ke shell login kamu. Kosongkan untuk shell biasa.</span>
                    <span id="sf-cmd-e" class="ferr">{{ errors.command }}</span>
                </div>
                <div class="fld">
                    <label for="sf-cwd">Folder kerja</label>
                    <input
                        id="sf-cwd"
                        v-model="form.cwd"
                        class="mono"
                        maxlength="1024"
                        spellcheck="false"
                        autocomplete="off"
                        placeholder="~/Work/project"
                        :aria-invalid="!!errors.cwd"
                        aria-describedby="sf-cwd-e"
                    />
                    <span id="sf-cwd-e" class="ferr">{{ errors.cwd }}</span>
                </div>
                <div class="fld">
                    <label for="sf-group">Grup</label>
                    <select
                        id="sf-group"
                        v-model="form.group_id"
                        :aria-invalid="!!errors.group_id"
                        aria-describedby="sf-group-e"
                    >
                        <option :value="null">Tanpa grup</option>
                        <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}</option>
                    </select>
                    <span id="sf-group-e" class="ferr">{{ errors.group_id }}</span>
                </div>
                <div class="fld">
                    <label for="sf-env">Variabel lingkungan</label>
                    <textarea
                        id="sf-env"
                        v-model="form.env"
                        class="mono"
                        rows="3"
                        spellcheck="false"
                        placeholder="NODE_ENV=development"
                        :aria-invalid="!!errors.env"
                        aria-describedby="sf-env-h sf-env-e"
                    />
                    <span id="sf-env-h" class="hint">Satu per baris, NAMA=nilai. Jangan simpan password di sini.</span>
                    <span id="sf-env-e" class="ferr">{{ errors.env }}</span>
                </div>
                <div class="fld">
                    <label for="sf-kw">Kata kunci alert</label>
                    <input
                        id="sf-kw"
                        v-model="form.keywords"
                        maxlength="512"
                        autocomplete="off"
                        placeholder="error, failed"
                        :aria-invalid="!!errors.keywords"
                        aria-describedby="sf-kw-h sf-kw-e"
                    />
                    <span id="sf-kw-h" class="hint">Pisahkan dengan koma. Tally kuning saat muncul di output.</span>
                    <span id="sf-kw-e" class="ferr">{{ errors.keywords }}</span>
                </div>
                <label class="chk"
                    ><input v-model="form.favorite" type="checkbox" />Favorit, selalu tampil di sidebar</label
                >
            </div>
            <div class="fact">
                <button type="submit" class="pri" :disabled="saving">{{ saving ? 'Menyimpan…' : 'Simpan' }}</button>
                <button type="button" @click="emit('close')">Batal</button>
            </div>
        </form>
    </aside>
</template>
