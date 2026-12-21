import { Form } from '@inertiajs/react';
import { Copy, Eye, EyeOff, KeyRound, Trash2 } from 'lucide-react';
import { type ComponentProps, useState } from 'react';
import { FieldError, PageHeading, Panel, PanelLink, fieldClass, primaryClass } from '@/components/admin/panel';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import AdminLayout from '@/layouts/AdminLayout';
import type { AdminUser } from '@/types/admin';

const usersURL = '/admin/users';

function PasswordInput({
    label,
    visible,
    onToggle,
    ...props
}: Pick<
    ComponentProps<typeof Input>,
    'id' | 'name' | 'required' | 'value' | 'onChange' | 'aria-describedby' | 'aria-invalid'
> & {
    label: string;
    visible: boolean;
    onToggle: () => void;
}) {
    return (
        <div className="relative">
            <Input
                {...props}
                autoCapitalize="none"
                autoComplete="new-password"
                className={`${fieldClass} pr-12`}
                spellCheck={false}
                type={visible ? 'text' : 'password'}
            />
            <Button
                aria-controls={props.id}
                aria-label={`${visible ? 'Hide' : 'Show'} ${label}`}
                className="absolute top-1/2 right-0.5 size-9 -translate-y-1/2 cursor-pointer text-[var(--admin-muted)]"
                onClick={onToggle}
                size="icon"
                type="button"
                variant="ghost"
            >
                {visible ? <EyeOff aria-hidden="true" /> : <Eye aria-hidden="true" />}
            </Button>
        </div>
    );
}

export default function UserEditor({ user, can_delete }: { user?: AdminUser; can_delete?: boolean }) {
    const [password, setPassword] = useState('');
    const [confirmation, setConfirmation] = useState('');
    const [currentPassword, setCurrentPassword] = useState('');
    const [passwordVisible, setPasswordVisible] = useState(false);
    const [confirmationVisible, setConfirmationVisible] = useState(false);
    const [generation, setGeneration] = useState<{ copyMessage: string } | null>(null);
    const action = user ? `${usersURL}/${user.id}` : usersURL;
    const title = user ? 'Edit user' : 'Add user';

    function maskPasswords() {
        setPasswordVisible(false);
        setConfirmationVisible(false);
    }

    function generatePassword() {
        const bytes = crypto.getRandomValues(new Uint8Array(24));
        const generated = btoa(String.fromCharCode(...bytes));
        setPassword(generated);
        setConfirmation(generated);
        maskPasswords();
        setGeneration({ copyMessage: 'Password generated.' });
    }

    async function copyPassword() {
        let copyMessage: string;
        try {
            await navigator.clipboard.writeText(password);
            copyMessage = 'Password copied.';
        } catch {
            copyMessage = 'Use the eye button to reveal the password and copy it manually.';
        }

        setGeneration((current) => (current === generation ? { copyMessage } : current));
    }

    return (
        <AdminLayout title={title}>
            <div className="text-sm">
                <PanelLink href={usersURL}>Back to users</PanelLink>
            </div>
            <PageHeading title={title} />
            <Panel title="Account details">
                <Form
                    action={action}
                    className="grid max-w-2xl gap-5 p-5 pt-0 sm:p-6 sm:pt-0"
                    disableWhileProcessing
                    method={user ? 'put' : 'post'}
                    onError={(errors) => {
                        if (errors.current_password) {
                            setCurrentPassword('');
                        }
                        if (errors.password) {
                            setPassword('');
                            setConfirmation('');
                            setGeneration(null);
                        }
                    }}
                    onStart={maskPasswords}
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-2">
                                <Label htmlFor="user-name">Name</Label>
                                <Input
                                    aria-invalid={Boolean(errors.name)}
                                    className={fieldClass}
                                    defaultValue={user?.name}
                                    id="user-name"
                                    maxLength={255}
                                    name="name"
                                    required
                                />
                                <FieldError>{errors.name}</FieldError>
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="user-email">Email address</Label>
                                <Input
                                    aria-invalid={Boolean(errors.email)}
                                    autoCapitalize="none"
                                    className={fieldClass}
                                    defaultValue={user?.email}
                                    id="user-email"
                                    maxLength={255}
                                    name="email"
                                    required
                                    spellCheck={false}
                                    type="email"
                                />
                                <FieldError>{errors.email}</FieldError>
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="user-password">{user ? 'New password' : 'Password'}</Label>
                                <PasswordInput
                                    aria-describedby="user-password-help"
                                    aria-invalid={Boolean(errors.password)}
                                    id="user-password"
                                    label={user ? 'new password' : 'password'}
                                    name="password"
                                    onChange={(event) => {
                                        setPassword(event.target.value);
                                        setGeneration(null);
                                    }}
                                    onToggle={() => setPasswordVisible((visible) => !visible)}
                                    required={!user}
                                    value={password}
                                    visible={passwordVisible}
                                />
                                <p className="text-sm text-[var(--admin-muted)]" id="user-password-help">
                                    Use at least 15 characters. {user && 'Leave blank to keep the current password.'}
                                </p>
                                <FieldError>{errors.password}</FieldError>
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="user-password-confirmation">Confirm password</Label>
                                <PasswordInput
                                    id="user-password-confirmation"
                                    label="password confirmation"
                                    name="password_confirmation"
                                    onChange={(event) => setConfirmation(event.target.value)}
                                    onToggle={() => setConfirmationVisible((visible) => !visible)}
                                    required={!user}
                                    value={confirmation}
                                    visible={confirmationVisible}
                                />
                            </div>
                            <div className="grid gap-2">
                                <div className="flex flex-wrap gap-2">
                                    <Button
                                        className="h-10 cursor-pointer rounded-xl"
                                        onClick={generatePassword}
                                        type="button"
                                        variant="outline"
                                    >
                                        <KeyRound aria-hidden="true" /> Generate password
                                    </Button>
                                    {generation && (
                                        <Button
                                            className="h-10 cursor-pointer rounded-xl"
                                            onClick={copyPassword}
                                            type="button"
                                            variant="outline"
                                        >
                                            <Copy aria-hidden="true" /> Copy password
                                        </Button>
                                    )}
                                </div>
                                <p className="text-sm text-[var(--admin-muted)] empty:hidden" role="status">
                                    {generation?.copyMessage}
                                </p>
                            </div>
                            {user && (
                                <div className="grid gap-2">
                                    <Label htmlFor="user-current-password">Your current password</Label>
                                    <Input
                                        aria-describedby="user-current-password-help"
                                        aria-invalid={Boolean(errors.current_password)}
                                        autoComplete="current-password"
                                        className={fieldClass}
                                        id="user-current-password"
                                        name="current_password"
                                        onChange={(event) => setCurrentPassword(event.target.value)}
                                        type="password"
                                        value={currentPassword}
                                    />
                                    <p className="text-sm text-[var(--admin-muted)]" id="user-current-password-help">
                                        Required to change the email address or password.
                                    </p>
                                    <FieldError>{errors.current_password}</FieldError>
                                </div>
                            )}
                            <div>
                                <Button className={primaryClass} disabled={processing} size="lg" type="submit">
                                    {user ? 'Save changes' : 'Create user'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Panel>
            {user && can_delete && (
                <Form
                    action={action}
                    className="justify-self-start"
                    method="delete"
                    onBefore={() => window.confirm(`Delete the account for ${user.email}? This cannot be undone.`)}
                >
                    {({ processing }) => (
                        <Button
                            className="cursor-pointer rounded-xl"
                            disabled={processing}
                            type="submit"
                            variant="destructive"
                        >
                            <Trash2 aria-hidden="true" /> Delete user
                        </Button>
                    )}
                </Form>
            )}
        </AdminLayout>
    );
}
