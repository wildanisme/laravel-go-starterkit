<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import Select from '@/components/ui/Select.vue';
import { menuTitle } from '@/composables/useMenuTitle';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Menu } from '@/types';

const props = defineProps<{ menus: Menu[]; menuId: number }>();

const form = useForm({
    menu_id: (props.menus.some((menu) => menu.id === props.menuId) ? props.menuId : null) as number | null,
    action: '',
    label: '',
});

const suggestions = ['view', 'create', 'update', 'delete', 'soft-delete', 'restore', 'export', 'import', 'approve'];
const menu = computed(() => props.menus.find((item) => item.id === form.menu_id));

const labelTouched = ref(false);
function labelFor(action: string): string {
    return action
        .split('-')
        .filter(Boolean)
        .map((word) => word[0].toUpperCase() + word.slice(1))
        .join(' ');
}

watch(
    () => form.action,
    (action) => {
        if (!labelTouched.value) form.label = labelFor(action);
    },
);
</script>

<template>
    <AppLayout title="New permission">
        <form class="grid max-w-2xl gap-6" @submit.prevent="form.post(admin('/permissions'))">
            <div
                class="grid gap-4 rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900"
            >
                <Field label="Menu" for="menu_id" :error="form.errors.menu_id">
                    <Select id="menu_id" v-model="form.menu_id" required :invalid="!!form.errors.menu_id">
                        <option :value="null" disabled>Pick a page menu…</option>
                        <option v-for="item in menus" :key="item.id" :value="item.id">{{ menuTitle(item) }}</option>
                    </Select>
                    <template #hint><span class="text-xs text-zinc-500">Groups have no permissions</span></template>
                </Field>
                <Field label="Action" for="action" :error="form.errors.action">
                    <Input
                        id="action"
                        v-model="form.action"
                        required
                        placeholder="e.g. export"
                        :invalid="!!form.errors.action"
                    />
                </Field>
                <div class="-mt-2 flex flex-wrap gap-1">
                    <button
                        v-for="action in suggestions"
                        :key="action"
                        type="button"
                        class="rounded-md border border-zinc-200 px-2 py-0.5 font-mono text-xs hover:bg-zinc-50 dark:border-zinc-700 dark:hover:bg-zinc-800"
                        @click="form.action = action"
                    >
                        {{ action }}
                    </button>
                </div>
                <Field label="Label" for="label" :error="form.errors.label">
                    <Input
                        id="label"
                        v-model="form.label"
                        required
                        :invalid="!!form.errors.label"
                        @input="labelTouched = true"
                    />
                </Field>
                <p class="rounded-md bg-zinc-50 px-3 py-2 text-sm dark:bg-zinc-800/50">
                    Permission name:
                    <code class="font-mono font-medium">{{ menu?.key ?? 'menu' }}.{{ form.action || 'action' }}</code>
                    <span class="block text-xs text-zinc-500 dark:text-zinc-400">
                        The menu and action can't change later, because routes check this name.
                    </span>
                </p>
            </div>
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/permissions')">Cancel</Button>
                <Button type="submit" :disabled="form.processing">Create permission</Button>
            </div>
        </form>
    </AppLayout>
</template>
