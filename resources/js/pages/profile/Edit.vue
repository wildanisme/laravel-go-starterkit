<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import AppearanceToggle from '@/components/AppearanceToggle.vue';
import Button from '@/components/ui/Button.vue';
import Card from '@/components/ui/Card.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { SharedProps } from '@/types';

const user = usePage<SharedProps>().props.auth.user!;
const impersonating = Boolean(usePage<SharedProps>().props.auth.impersonator);

const profile = useForm({ name: user.name, email: user.email, current_password: '' });
const changingEmail = computed(() => profile.email.trim().toLowerCase() !== user.email.toLowerCase());

function updateProfile() {
    profile
        .transform((data) => (changingEmail.value ? data : { ...data, current_password: '' }))
        .put(admin('/profile'), { preserveScroll: true, onFinish: () => profile.reset('current_password') });
}

const password = useForm({ current_password: '', password: '', password_confirmation: '' });
function updatePassword() {
    password.put(admin('/profile/password'), {
        errorBag: 'updatePassword',
        preserveScroll: true,
        onSuccess: () => password.reset(),
        onError: () => password.reset('current_password'),
    });
}

const sessions = useForm({ password: '' });
function logoutOtherDevices() {
    sessions.delete(admin('/profile/other-sessions'), {
        errorBag: 'logoutOtherDevices',
        preserveScroll: true,
        onFinish: () => sessions.reset(),
    });
}

const confirmingDeletion = ref(false);
const deletion = useForm({ password: '' });
function deleteAccount() {
    deletion.delete(admin('/profile'), {
        errorBag: 'deleteAccount',
        preserveScroll: true,
        onError: () => deletion.reset(),
    });
}
</script>

<template>
    <AppLayout title="Profile">
        <div class="grid max-w-5xl gap-6">
            <Card title="Profile information" description="Your name and the email address you log in with.">
                <form class="grid max-w-md gap-4" @submit.prevent="updateProfile">
                    <Field label="Name" for="name" :error="profile.errors.name">
                        <Input
                            id="name"
                            v-model="profile.name"
                            required
                            autocomplete="name"
                            :invalid="!!profile.errors.name"
                        />
                    </Field>
                    <Field label="Email address" for="email" :error="profile.errors.email">
                        <Input
                            id="email"
                            v-model="profile.email"
                            type="email"
                            required
                            autocomplete="username"
                            :invalid="!!profile.errors.email"
                        />
                    </Field>
                    <Field
                        v-if="changingEmail"
                        label="Current password"
                        for="profile_current_password"
                        :error="profile.errors.current_password"
                    >
                        <template #hint><span class="text-xs text-muted">Needed to change your email</span></template>
                        <Input
                            id="profile_current_password"
                            v-model="profile.current_password"
                            type="password"
                            required
                            autocomplete="current-password"
                            :invalid="!!profile.errors.current_password"
                        />
                    </Field>
                    <div>
                        <Button type="submit" :disabled="profile.processing || !profile.isDirty">Save</Button>
                    </div>
                </form>
            </Card>

            <Card
                v-if="impersonating"
                title="Password and account"
                description="Only the account’s owner can change these."
            >
                <p class="text-muted">
                    Changing the password, logging out other devices and deleting the account are hidden while you
                    impersonate. Stop impersonating to return to your own account.
                </p>
            </Card>

            <Card
                v-if="!impersonating"
                title="Password"
                description="Changing your password logs you out on every other device."
            >
                <form class="grid max-w-md gap-4" @submit.prevent="updatePassword">
                    <Field label="Current password" for="current_password" :error="password.errors.current_password">
                        <Input
                            id="current_password"
                            v-model="password.current_password"
                            type="password"
                            required
                            autocomplete="current-password"
                            :invalid="!!password.errors.current_password"
                        />
                    </Field>
                    <Field label="New password" for="password" :error="password.errors.password">
                        <Input
                            id="password"
                            v-model="password.password"
                            type="password"
                            required
                            autocomplete="new-password"
                            :invalid="!!password.errors.password"
                        />
                    </Field>
                    <Field label="Confirm new password" for="password_confirmation">
                        <Input
                            id="password_confirmation"
                            v-model="password.password_confirmation"
                            type="password"
                            required
                            autocomplete="new-password"
                        />
                    </Field>
                    <div>
                        <Button type="submit" variant="secondary" :disabled="password.processing"
                            >Update password</Button
                        >
                    </div>
                </form>
            </Card>

            <Card title="Appearance" description="Saved in this browser.">
                <AppearanceToggle />
            </Card>

            <Card
                v-if="!impersonating"
                title="Other devices"
                description="If you stayed logged in somewhere else, such as a shared computer, log out there from here."
            >
                <form class="grid max-w-md gap-4" @submit.prevent="logoutOtherDevices">
                    <Field label="Confirm your password" for="sessions_password" :error="sessions.errors.password">
                        <Input
                            id="sessions_password"
                            v-model="sessions.password"
                            type="password"
                            required
                            autocomplete="current-password"
                            :invalid="!!sessions.errors.password"
                        />
                    </Field>
                    <div>
                        <Button type="submit" variant="secondary" :disabled="sessions.processing"
                            >Log out other devices</Button
                        >
                    </div>
                </form>
            </Card>

            <Card
                v-if="!impersonating"
                title="Delete account"
                description="Your account is deactivated right away. An administrator can still restore it from the trash."
                tone="danger"
            >
                <Button variant="secondary" class="text-bad" @click="confirmingDeletion = true">Delete account</Button>
            </Card>
        </div>

        <ConfirmDialog
            :open="confirmingDeletion"
            title="Delete your account?"
            description="You will be logged out immediately. Enter your password to confirm."
            confirm-label="Delete account"
            :processing="deletion.processing"
            @confirm="deleteAccount"
            @cancel="
                confirmingDeletion = false;
                deletion.reset();
                deletion.clearErrors();
            "
        >
            <Field label="Password" for="delete_password" :error="deletion.errors.password" class="mt-4">
                <Input
                    id="delete_password"
                    v-model="deletion.password"
                    type="password"
                    autocomplete="current-password"
                    :invalid="!!deletion.errors.password"
                    @keydown.enter.prevent="deleteAccount"
                />
            </Field>
        </ConfirmDialog>
    </AppLayout>
</template>
