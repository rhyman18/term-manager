<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { router, usePage } from '@inertiajs/vue3';
import {
    IconArrowUp,
    IconCheck,
    IconFolder,
    IconFolderOff,
    IconList,
    IconPencil,
    IconPlayerPlay,
    IconPlus,
    IconSearch,
    IconStar,
    IconStarFilled,
    IconTrash,
    IconX,
} from '@tabler/icons-vue';
import ShortcutForm from './ShortcutForm.vue';
import { launchShortcut, showToast, wall } from '../../composables/useWall';
import { api, errorText } from '../../lib/api';
import type { Group, SharedProps, Shortcut } from '../../types';

const props = defineProps<{ groups: Group[] }>();
const page = usePage<SharedProps>();

type Filter = 'all' | 'fav' | 'none' | number;
type Sort = 'name' | 'used' | 'created';

const filter = ref<Filter>('all');
const q = ref('');
const sort = ref<Sort>('name');
const picked = ref(new Set<number>());
const editing = ref<Shortcut | 'new' | null>(null);
const moveTo = ref<number | null>(null);
const newGroup = ref('');
const renaming = ref<number | null>(null);
const renameText = ref('');

const all = computed(() => page.props.shortcuts);
const count = (f: Filter) => all.value.filter((s) => matches(s, f)).length;
const rtf = new Intl.RelativeTimeFormat('id', { numeric: 'auto' });

function matches(s: Shortcut, f: Filter): boolean {
    if (f === 'fav') return s.favorite;
    if (f === 'none') return s.group_id === null;
    if (typeof f === 'number') return s.group_id === f;
    return true;
}

// shortcut: client-side filter and sort, paginate on the server if shortcuts grow past ~1000.
const rows = computed(() => {
    const needle = q.value.trim().toLowerCase();
    const list = all.value.filter(
        (s) =>
            matches(s, filter.value) &&
            (!needle || [s.name, s.command, s.cwd, s.keywords].some((v) => v.toLowerCase().includes(needle))),
    );
    const by: Record<Sort, (a: Shortcut, b: Shortcut) => number> = {
        name: (a, b) => a.name.localeCompare(b.name, 'id'),
        used: (a, b) => (b.last_used_at ?? '').localeCompare(a.last_used_at ?? ''),
        created: (a, b) => b.created_at.localeCompare(a.created_at),
    };

    return list.sort(by[sort.value]);
});
const allPicked = computed(() => rows.value.length > 0 && rows.value.every((s) => picked.value.has(s.id)));
const groupName = (id: number | null) => props.groups.find((g) => g.id === id)?.name ?? '';

watch(filter, () => (picked.value = new Set()));
watch(
    () => wall.newShortcut,
    (on) => {
        if (!on) return;
        wall.newShortcut = false;
        editing.value = 'new';
    },
    { immediate: true },
);

const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ['year', 31557600],
    ['month', 2629800],
    ['week', 604800],
    ['day', 86400],
    ['hour', 3600],
    ['minute', 60],
];

function ago(iso: string | null): string {
    if (!iso) return 'belum pernah';
    const secs = (Date.parse(iso) - Date.now()) / 1000;
    for (const [unit, size] of units) {
        if (Math.abs(secs) >= size) return rtf.format(Math.round(secs / size), unit);
    }

    return 'baru saja';
}

function reload(): void {
    router.reload({ only: ['shortcuts', 'groups', 'trash', 'workspaces'] });
}

function toggle(id: number): void {
    const next = new Set(picked.value);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    picked.value = next;
}

function toggleAll(): void {
    picked.value = allPicked.value ? new Set() : new Set(rows.value.map((s) => s.id));
}

async function patch(s: Shortcut, body: Record<string, unknown>): Promise<void> {
    try {
        await api('PATCH', `/shortcuts/${s.id}`, body);
        reload();
    } catch (err) {
        showToast(errorText(err));
    }
}

async function restore(ids: number[]): Promise<void> {
    try {
        for (const id of ids) await api('POST', `/shortcuts/${id}/restore`);
    } catch (err) {
        showToast(errorText(err));
    }
    reload();
}

async function remove(s: Shortcut): Promise<void> {
    try {
        await api('DELETE', `/shortcuts/${s.id}`);
        if (editing.value !== 'new' && editing.value?.id === s.id) editing.value = null;
        reload();
        showToast(`“${s.name}” dipindah ke Sampah.`, { label: 'Urungkan', run: () => restore([s.id]) });
    } catch (err) {
        showToast(errorText(err));
    }
}

async function bulk(action: 'favorite' | 'unfavorite' | 'move' | 'delete'): Promise<void> {
    const ids = [...picked.value];
    try {
        await api('POST', '/shortcuts/bulk', { ids, action, group_id: action === 'move' ? moveTo.value : null });
        picked.value = new Set();
        reload();
        if (action === 'delete') {
            showToast(`${ids.length} shortcut dipindah ke Sampah.`, { label: 'Urungkan', run: () => restore(ids) });
        }
    } catch (err) {
        showToast(errorText(err));
    }
}

function saved(s: Shortcut): void {
    editing.value = null;
    reload();
    showToast(`“${s.name}” disimpan.`);
}

async function addGroup(): Promise<void> {
    const name = newGroup.value.trim();
    if (!name) return;
    try {
        const g = await api<Group>('POST', '/groups', { name });
        newGroup.value = '';
        filter.value = g.id;
        reload();
    } catch (err) {
        showToast(errorText(err));
    }
}

function startRename(g: Group): void {
    renaming.value = g.id;
    renameText.value = g.name;
    void nextTick(() => document.getElementById(`gr-${g.id}`)?.focus());
}

async function rename(g: Group): Promise<void> {
    if (renaming.value !== g.id) return;
    const name = renameText.value.trim();
    renaming.value = null;
    if (!name || name === g.name) return;
    try {
        await api('PUT', `/groups/${g.id}`, { name });
        reload();
    } catch (err) {
        showToast(errorText(err));
    }
}

async function raiseGroup(i: number): Promise<void> {
    const list = [...props.groups];
    [list[i - 1], list[i]] = [list[i], list[i - 1]];
    try {
        await Promise.all(
            list.map((g, k) => (g.sort === k ? null : api('PUT', `/groups/${g.id}`, { name: g.name, sort: k }))),
        );
    } catch (err) {
        showToast(errorText(err));
    }
    reload();
}

async function removeGroup(g: Group): Promise<void> {
    try {
        await api('DELETE', `/groups/${g.id}`);
        if (filter.value === g.id) filter.value = 'all';
        reload();
        showToast(`Grup “${g.name}” dihapus. Shortcut di dalamnya pindah ke Tanpa grup.`, {
            label: 'Urungkan',
            run: async () => {
                await api('POST', `/groups/${g.id}/restore`).catch((err) => showToast(errorText(err)));
                reload();
            },
        });
    } catch (err) {
        showToast(errorText(err));
    }
}
</script>

<template>
    <div class="mbody">
        <nav class="flt" aria-label="Filter shortcut">
            <button
                v-for="f in [
                    { key: 'all', label: 'Semua', icon: IconList },
                    { key: 'fav', label: 'Favorit', icon: IconStar },
                    { key: 'none', label: 'Tanpa grup', icon: IconFolderOff },
                ] as const"
                :key="f.key"
                type="button"
                class="fi"
                :aria-current="filter === f.key ? 'true' : undefined"
                @click="filter = f.key"
            >
                <component :is="f.icon" class="ic" /><span class="l">{{ f.label }}</span
                ><span class="n">{{ count(f.key) }}</span>
            </button>
            <div class="gh">Grup</div>
            <div v-for="(g, i) in groups" :key="g.id" class="grp">
                <input
                    v-if="renaming === g.id"
                    :id="`gr-${g.id}`"
                    v-model="renameText"
                    maxlength="60"
                    :aria-label="`Nama baru grup ${g.name}`"
                    @keydown.enter.prevent="rename(g)"
                    @keydown.esc="renaming = null"
                    @blur="rename(g)"
                />
                <template v-else>
                    <button
                        type="button"
                        class="fi"
                        :aria-current="filter === g.id ? 'true' : undefined"
                        @click="filter = g.id"
                        @dblclick="startRename(g)"
                    >
                        <IconFolder class="ic" /><span class="l">{{ g.name }}</span
                        ><span class="n">{{ count(g.id) }}</span>
                    </button>
                    <button
                        type="button"
                        class="ghost gx"
                        :aria-label="`Ganti nama grup ${g.name}`"
                        @click="startRename(g)"
                    >
                        <IconPencil class="ic" />
                    </button>
                    <button
                        v-if="i > 0"
                        type="button"
                        class="ghost gx"
                        :aria-label="`Naikkan grup ${g.name}`"
                        @click="raiseGroup(i)"
                    >
                        <IconArrowUp class="ic" />
                    </button>
                    <button type="button" class="ghost gx" :aria-label="`Hapus grup ${g.name}`" @click="removeGroup(g)">
                        <IconTrash class="ic" />
                    </button>
                </template>
            </div>
            <p v-if="!groups.length" class="note" style="padding: 0 8px">Belum ada grup.</p>
            <form class="grp" style="margin-top: 6px; gap: 4px" @submit.prevent="addGroup">
                <input v-model="newGroup" maxlength="60" placeholder="Grup baru" aria-label="Nama grup baru" />
                <button type="submit" class="ghost" aria-label="Tambah grup" :disabled="!newGroup.trim()">
                    <IconPlus class="ic" />
                </button>
            </form>
        </nav>

        <div class="tblw">
            <div v-if="picked.size" class="tbar bulk" role="toolbar" aria-label="Aksi untuk shortcut terpilih">
                <strong class="num">{{ picked.size }} dipilih</strong>
                <button type="button" @click="bulk('favorite')"><IconStarFilled class="ic" />Favorit</button>
                <button type="button" @click="bulk('unfavorite')"><IconStar class="ic" />Lepas favorit</button>
                <select v-model="moveTo" aria-label="Grup tujuan">
                    <option :value="null">Tanpa grup</option>
                    <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}</option>
                </select>
                <button type="button" @click="bulk('move')"><IconFolder class="ic" />Pindah</button>
                <button type="button" class="danger" @click="bulk('delete')"><IconTrash class="ic" />Hapus</button>
                <button type="button" class="ghost" style="margin-left: auto" @click="picked = new Set()">
                    <IconX class="ic" />Batal pilih
                </button>
            </div>
            <div v-else class="tbar">
                <label class="sbox">
                    <IconSearch class="ic" />
                    <input
                        v-model="q"
                        type="search"
                        placeholder="Cari nama, command, folder"
                        aria-label="Cari shortcut"
                    />
                </label>
                <select v-model="sort" aria-label="Urutkan shortcut">
                    <option value="name">Urut nama</option>
                    <option value="used">Terakhir dipakai</option>
                    <option value="created">Terbaru dibuat</option>
                </select>
                <span class="cnt">{{ rows.length }} dari {{ all.length }}</span>
            </div>
            <div class="tscroll">
                <table>
                    <colgroup>
                        <col style="width: 40px" />
                        <col style="width: 40px" />
                        <col style="width: 20%" />
                        <col />
                        <col style="width: 18%" />
                        <col style="width: 12%" />
                        <col style="width: 13%" />
                        <col style="width: 112px" />
                    </colgroup>
                    <thead>
                        <tr>
                            <th>
                                <input
                                    type="checkbox"
                                    :checked="allPicked"
                                    :disabled="!rows.length"
                                    aria-label="Pilih semua shortcut yang tampil"
                                    @change="toggleAll"
                                />
                            </th>
                            <th><span class="vh">Favorit</span></th>
                            <th>
                                <button
                                    type="button"
                                    class="sort"
                                    :aria-pressed="sort === 'name'"
                                    @click="sort = 'name'"
                                >
                                    Nama
                                </button>
                            </th>
                            <th>Command</th>
                            <th>Folder</th>
                            <th>Grup</th>
                            <th>
                                <button
                                    type="button"
                                    class="sort"
                                    :aria-pressed="sort === 'used'"
                                    @click="sort = 'used'"
                                >
                                    Terakhir dipakai
                                </button>
                            </th>
                            <th><span class="vh">Aksi</span></th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr
                            v-for="s in rows"
                            :key="s.id"
                            :class="{ sel: picked.has(s.id), ed: editing !== 'new' && editing?.id === s.id }"
                        >
                            <td>
                                <input
                                    type="checkbox"
                                    :checked="picked.has(s.id)"
                                    :aria-label="`Pilih ${s.name}`"
                                    @change="toggle(s.id)"
                                />
                            </td>
                            <td>
                                <button
                                    type="button"
                                    class="ghost star"
                                    :class="{ fav: s.favorite }"
                                    :aria-pressed="s.favorite"
                                    :aria-label="`Favorit ${s.name}`"
                                    @click="patch(s, { favorite: !s.favorite })"
                                >
                                    <component :is="s.favorite ? IconStarFilled : IconStar" class="ic" />
                                </button>
                            </td>
                            <td :title="s.name">{{ s.name }}</td>
                            <td class="mono" :title="s.command">{{ s.command || 'shell' }}</td>
                            <td class="mono dim" :title="s.cwd">{{ s.cwd || '~' }}</td>
                            <td class="dim">{{ groupName(s.group_id) || '—' }}</td>
                            <td class="dim num">{{ ago(s.last_used_at) }}</td>
                            <td class="acts">
                                <button
                                    type="button"
                                    class="ghost"
                                    :aria-label="`Jalankan ${s.name}`"
                                    title="Jalankan"
                                    @click="launchShortcut(s, false)"
                                >
                                    <IconPlayerPlay class="ic" />
                                </button>
                                <button
                                    type="button"
                                    class="ghost"
                                    :aria-label="`Edit ${s.name}`"
                                    title="Edit"
                                    @click="editing = s"
                                >
                                    <IconPencil class="ic" />
                                </button>
                                <button
                                    type="button"
                                    class="ghost danger"
                                    :aria-label="`Hapus ${s.name}`"
                                    title="Hapus"
                                    @click="remove(s)"
                                >
                                    <IconTrash class="ic" />
                                </button>
                            </td>
                        </tr>
                    </tbody>
                </table>
                <div v-if="!rows.length" class="empty">
                    <template v-if="all.length">
                        <p>Tidak ada shortcut yang cocok.</p>
                        <button type="button" @click="((q = ''), (filter = 'all'))">
                            <IconCheck class="ic" />Tampilkan semua
                        </button>
                    </template>
                    <template v-else>
                        <p>Belum ada shortcut. Simpan perintah yang sering kamu jalankan, lengkap dengan foldernya.</p>
                        <button type="button" class="pri" @click="editing = 'new'">
                            <IconPlus class="ic" />Shortcut baru
                        </button>
                    </template>
                </div>
            </div>
        </div>

        <ShortcutForm
            v-if="editing"
            :key="editing === 'new' ? 'new' : editing.id"
            :shortcut="editing === 'new' ? null : editing"
            :groups="groups"
            :group-id="typeof filter === 'number' ? filter : null"
            @close="editing = null"
            @saved="saved"
        />
    </div>
</template>
