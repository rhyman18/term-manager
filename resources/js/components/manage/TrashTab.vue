<script setup lang="ts">
import { computed } from 'vue';
import { router } from '@inertiajs/vue3';
import { IconArrowBackUp } from '@tabler/icons-vue';
import { showToast } from '../../composables/useWall';
import { api, errorText } from '../../lib/api';
import type { Trash } from '../../types';

const props = defineProps<{ trash: Trash }>();

const kinds = { shortcuts: 'Shortcut', groups: 'Grup', workspaces: 'Workspace' } as const;
const fmt = new Intl.DateTimeFormat('id', { dateStyle: 'medium', timeStyle: 'short' });

const items = computed(() =>
    (Object.keys(kinds) as (keyof typeof kinds)[])
        .flatMap((kind) =>
            props.trash[kind].map((item) => ({
                key: `${kind}-${item.id}`,
                kind,
                id: item.id,
                name: item.name,
                deleted: item.deleted_at ?? '',
            })),
        )
        .sort((a, b) => b.deleted.localeCompare(a.deleted)),
);

async function restore(kind: keyof typeof kinds, id: number, name: string): Promise<void> {
    try {
        await api('POST', `/${kind}/${id}/restore`);
        router.reload({ only: ['trash', 'shortcuts', 'groups', 'workspaces'] });
        showToast(`“${name}” dipulihkan.`);
    } catch (err) {
        showToast(errorText(err));
    }
}
</script>

<template>
    <div class="trash">
        <p class="note">Item yang dihapus tersimpan di sini dan tidak dibuang otomatis.</p>
        <div class="tscroll">
            <table v-if="items.length">
                <colgroup>
                    <col style="width: 14%" />
                    <col />
                    <col style="width: 22%" />
                    <col style="width: 140px" />
                </colgroup>
                <thead>
                    <tr>
                        <th>Jenis</th>
                        <th>Nama</th>
                        <th>Dihapus</th>
                        <th><span class="vh">Aksi</span></th>
                    </tr>
                </thead>
                <tbody>
                    <tr v-for="item in items" :key="item.key">
                        <td class="dim">{{ kinds[item.kind] }}</td>
                        <td :title="item.name">{{ item.name }}</td>
                        <td class="dim num">{{ item.deleted ? fmt.format(new Date(item.deleted)) : '' }}</td>
                        <td class="acts">
                            <button type="button" @click="restore(item.kind, item.id, item.name)">
                                <IconArrowBackUp class="ic" />Pulihkan
                            </button>
                        </td>
                    </tr>
                </tbody>
            </table>
            <div v-else class="empty"><p>Sampah kosong.</p></div>
        </div>
    </div>
</template>
