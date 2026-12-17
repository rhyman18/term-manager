<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import {
    IconArrowDown,
    IconArrowUp,
    IconLayoutGrid,
    IconPlayerPlay,
    IconPlus,
    IconSquareX,
    IconTrash,
    IconX,
} from '@tabler/icons-vue';
import { enterMode, openWorkspace, showToast, wall } from '../../composables/useWall';
import { api, ApiError, errorText } from '../../lib/api';
import type { SharedProps, Shortcut, Workspace } from '../../types';

const page = usePage<SharedProps>();
const workspaces = computed(() => page.props.workspaces);
const shortcuts = computed(() => new Map(page.props.shortcuts.map((s) => [s.id, s])));
const selected = ref<number | 'new' | null>(workspaces.value[0]?.id ?? null);
const draft = reactive({ name: '', ids: [] as number[] });
const adding = ref<number | null>(null);
const error = ref('');
const saving = ref(false);

const current = computed(() => workspaces.value.find((w) => w.id === selected.value) ?? null);
const members = computed(() => draft.ids.map((id) => shortcuts.value.get(id)).filter((s): s is Shortcut => !!s));
const addable = computed(() => page.props.shortcuts.filter((s) => !draft.ids.includes(s.id)));
const dirty = computed(
    () =>
        selected.value === 'new' ||
        draft.name !== current.value?.name ||
        draft.ids.join() !== current.value?.shortcut_ids.join(),
);
const running = (id: number) => wall.sessions.filter((s) => s.workspace_id === id && !s.stopped).length;

watch(
    [selected, current],
    () => {
        draft.name = current.value?.name ?? '';
        draft.ids = [...(current.value?.shortcut_ids ?? [])];
        error.value = '';
    },
    { immediate: true },
);

function reload(): void {
    router.reload({ only: ['workspaces', 'trash'] });
}

function create(): void {
    selected.value = 'new';
    void nextTick(() => document.getElementById('ws-name')?.focus());
}

function move(i: number, step: number): void {
    const j = i + step;
    [draft.ids[i], draft.ids[j]] = [draft.ids[j], draft.ids[i]];
}

function add(): void {
    if (adding.value !== null) draft.ids.push(adding.value);
    adding.value = null;
}

async function save(): Promise<void> {
    if (!draft.name.trim()) {
        error.value = 'Nama wajib diisi.';
        return;
    }
    saving.value = true;
    try {
        const body = { name: draft.name.trim(), shortcut_ids: draft.ids };
        const w =
            selected.value === 'new'
                ? await api<Workspace>('POST', '/workspaces', body)
                : await api<Workspace>('PUT', `/workspaces/${selected.value}`, body);
        selected.value = w.id;
        reload();
        showToast(`Workspace “${w.name}” disimpan.`);
    } catch (err) {
        error.value = err instanceof ApiError ? (Object.values(err.errors)[0]?.[0] ?? err.message) : errorText(err);
    } finally {
        saving.value = false;
    }
}

async function reorder(i: number, step: number): Promise<void> {
    const list = [...workspaces.value];
    [list[i], list[i + step]] = [list[i + step], list[i]];
    try {
        await Promise.all(
            list.map((w, sort) =>
                w.sort === sort
                    ? null
                    : api('PUT', `/workspaces/${w.id}`, { name: w.name, sort, shortcut_ids: w.shortcut_ids }),
            ),
        );
    } catch (err) {
        showToast(errorText(err));
    }
    reload();
}

async function remove(w: Workspace): Promise<void> {
    try {
        await api('DELETE', `/workspaces/${w.id}`);
        selected.value = workspaces.value.find((x) => x.id !== w.id)?.id ?? null;
        reload();
        showToast(`Workspace “${w.name}” dipindah ke Sampah. Sesinya tetap berjalan.`, {
            label: 'Urungkan',
            run: async () => {
                await api('POST', `/workspaces/${w.id}/restore`).catch((err) => showToast(errorText(err)));
                reload();
            },
        });
    } catch (err) {
        showToast(errorText(err));
    }
}

function showOnWall(w: Workspace): void {
    router.visit('/?ws=' + w.id);
}

function run(w: Workspace): void {
    router.visit('/?ws=' + w.id, { onSuccess: () => void openWorkspace(w) });
}
</script>

<template>
    <div class="wsgrid">
        <nav class="wslist" aria-label="Daftar workspace">
            <button type="button" class="pri" style="margin: 0 0 10px" @click="create">
                <IconPlus class="ic" />Workspace baru
            </button>
            <p v-if="!workspaces.length" class="note">
                Belum ada workspace. Kumpulkan shortcut yang biasa jalan bersama.
            </p>
            <template v-for="(w, i) in workspaces" :key="w.id">
                <div class="wrow">
                    <button
                        type="button"
                        class="wpick"
                        :aria-current="selected === w.id ? 'true' : undefined"
                        @click="selected = w.id"
                    >
                        <span>{{ w.name }}</span>
                        <span class="n num">{{
                            running(w.id) ? running(w.id) + ' run' : w.shortcut_ids.length + ' shortcut'
                        }}</span>
                    </button>
                    <button
                        type="button"
                        class="ghost"
                        :aria-label="`Naikkan ${w.name}`"
                        :disabled="i === 0"
                        @click="reorder(i, -1)"
                    >
                        <IconArrowUp class="ic" />
                    </button>
                    <button
                        type="button"
                        class="ghost"
                        :aria-label="`Turunkan ${w.name}`"
                        :disabled="i === workspaces.length - 1"
                        @click="reorder(i, 1)"
                    >
                        <IconArrowDown class="ic" />
                    </button>
                </div>
                <div
                    v-if="i === page.props.settings.sidebar_workspaces - 1 && i < workspaces.length - 1"
                    class="cut"
                    role="separator"
                >
                    batas sidebar
                </div>
            </template>
        </nav>

        <section v-if="selected !== null" class="wsed" aria-labelledby="ws-title">
            <h2 id="ws-title">{{ selected === 'new' ? 'Workspace baru' : draft.name || 'Workspace' }}</h2>
            <form class="fld" @submit.prevent="save">
                <label for="ws-name">Nama</label>
                <input
                    id="ws-name"
                    v-model="draft.name"
                    maxlength="80"
                    autocomplete="off"
                    :aria-invalid="!!error"
                    aria-describedby="ws-err"
                />
                <span id="ws-err" class="ferr" role="alert">{{ error }}</span>
            </form>

            <div class="fld">
                <span id="ws-list" class="note">Shortcut, dijalankan berurutan dari atas</span>
                <ol class="olist" aria-labelledby="ws-list" style="margin: 0; padding: 0; list-style: none">
                    <li v-for="(s, i) in members" :key="s.id" class="oit">
                        <span class="ix">{{ i + 1 }}</span>
                        <span class="t"
                            ><span>{{ s.name }}</span><span class="sub">{{ s.command || 'shell' }}</span></span
                        >
                        <button
                            type="button"
                            class="ghost"
                            :aria-label="`Naikkan ${s.name}`"
                            :disabled="i === 0"
                            @click="move(i, -1)"
                        >
                            <IconArrowUp class="ic" />
                        </button>
                        <button
                            type="button"
                            class="ghost"
                            :aria-label="`Turunkan ${s.name}`"
                            :disabled="i === members.length - 1"
                            @click="move(i, 1)"
                        >
                            <IconArrowDown class="ic" />
                        </button>
                        <button
                            type="button"
                            class="ghost"
                            :aria-label="`Keluarkan ${s.name}`"
                            @click="draft.ids.splice(i, 1)"
                        >
                            <IconX class="ic" />
                        </button>
                    </li>
                    <li v-if="!members.length" class="oempty">Belum ada shortcut di workspace ini.</li>
                </ol>
            </div>
            <div class="addrow">
                <select v-model="adding" aria-label="Shortcut yang mau ditambahkan" :disabled="!addable.length">
                    <option :value="null">
                        {{ addable.length ? 'Pilih shortcut…' : 'Semua shortcut sudah masuk' }}
                    </option>
                    <option v-for="s in addable" :key="s.id" :value="s.id">{{ s.name }}</option>
                </select>
                <button type="button" :disabled="adding === null" @click="add"><IconPlus class="ic" />Tambah</button>
            </div>

            <div class="wact">
                <button type="button" class="pri" :disabled="saving || !dirty" @click="save">
                    {{ saving ? 'Menyimpan…' : 'Simpan' }}
                </button>
                <template v-if="current">
                    <button type="button" @click="showOnWall(current)">
                        <IconLayoutGrid class="ic" />Buka di dinding
                    </button>
                    <button type="button" :disabled="dirty" @click="run(current)">
                        <IconPlayerPlay class="ic" />Jalankan
                    </button>
                    <button v-if="running(current.id)" type="button" @click="enterMode('close', current.id)">
                        <IconSquareX class="ic" />Pilih sesi untuk ditutup ({{ running(current.id) }} run)
                    </button>
                    <button type="button" class="danger" @click="remove(current)"><IconTrash class="ic" />Hapus</button>
                </template>
            </div>
        </section>
        <div v-else class="empty">
            <p>Pilih workspace di kiri, atau buat yang baru.</p>
        </div>
    </div>
</template>
