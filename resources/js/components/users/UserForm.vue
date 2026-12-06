<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';

import Checkbox from '@/components/ui/Checkbox.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import InputError from '@/components/ui/InputError.vue';
import type { Role } from '@/types';

export interface UserFormData {
    name: string;
    email: string;
    password: string;
    password_confirmation: string;
    is_active: boolean;
    role_ids: number[];
}

defineProps<{ form: InertiaForm<UserFormData>; roles: Role[]; editing?: boolean }>();
</script>

<template>
    <div class="grid gap-6 rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
        <div class="grid gap-4 sm:grid-cols-2">
            <Field label="Name" for="name" :error="form.errors.name">
                <Input id="name" v-model="form.name" autocomplete="off" required :invalid="!!form.errors.name" />
            </Field>
            <Field label="Email address" for="email" :error="form.errors.email">
                <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    autocomplete="off"
                    required
                    :invalid="!!form.errors.email"
                />
            </Field>
            <Field :label="editing ? 'New password' : 'Password'" for="password" :error="form.errors.password">
                <Input
                    id="password"
                    v-model="form.password"
                    type="password"
                    autocomplete="new-password"
                    :required="!editing"
                    :placeholder="editing ? 'Leave blank to keep the current password' : ''"
                    :invalid="!!form.errors.password"
                />
            </Field>
            <Field label="Confirm password" for="password_confirmation">
                <Input
                    id="password_confirmation"
                    v-model="form.password_confirmation"
                    type="password"
                    autocomplete="new-password"
                    :required="!editing"
                />
            </Field>
        </div>

        <fieldset class="grid gap-2">
            <legend class="mb-2 text-sm font-medium">Roles</legend>
            <div class="grid gap-2 sm:grid-cols-3">
                <label
                    v-for="role in roles"
                    :key="role.id"
                    class="flex items-center gap-2 rounded-md border border-zinc-200 px-3 py-2 text-sm dark:border-zinc-800"
                >
                    <input
                        v-model="form.role_ids"
                        type="checkbox"
                        :value="role.id"
                        class="size-4 accent-zinc-900 dark:accent-white"
                    />
                    {{ role.label }}
                </label>
            </div>
            <InputError :message="form.errors.role_ids" />
        </fieldset>

        <div class="grid gap-1">
            <label class="flex items-center gap-2 text-sm">
                <Checkbox v-model="form.is_active" />
                Active — inactive users cannot log in
            </label>
            <InputError :message="form.errors.is_active" />
        </div>
    </div>
</template>
