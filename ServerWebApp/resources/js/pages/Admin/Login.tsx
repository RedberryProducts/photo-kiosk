import { Form, Head } from '@inertiajs/react';
import { Eye, EyeOff, LockKeyhole, Mail } from 'lucide-react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const inputClassName =
    'h-12 rounded-xl border-stone-300 bg-stone-50 pl-11 text-stone-950 placeholder:text-stone-500 focus-visible:border-[#ba412b] focus-visible:ring-[#ba412b]/25 md:text-base dark:border-stone-600 dark:bg-stone-950/50 dark:text-stone-100 dark:placeholder:text-stone-400 dark:focus-visible:border-[#ff927a] dark:focus-visible:ring-[#ff927a]/30';

const fieldIconClassName =
    'pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-stone-500 dark:text-stone-400';

const errorClassName = 'text-sm text-red-700 dark:text-red-300';

export default function Login() {
    const [showPassword, setShowPassword] = useState(false);

    return (
        <>
            <Head title="Admin login" />

            <main className="relative isolate grid min-h-dvh place-items-center overflow-hidden bg-[#f8f5f2] px-4 py-10 text-stone-950 scheme-light sm:px-6 dark:bg-[#161210] dark:text-stone-100 dark:scheme-dark">
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(ellipse_at_top,#ffe2d5,transparent_65%)] dark:bg-[radial-gradient(ellipse_at_top,#49271f,transparent_65%)]"
                />
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 -z-10 mask-[linear-gradient(to_bottom,black,transparent_72%)] bg-[radial-gradient(circle,#bc806c_1px,transparent_1px)] bg-size-[20px_20px] opacity-25 dark:opacity-20"
                />

                <Card className="w-full max-w-[26rem] gap-8 rounded-[1.75rem] border border-stone-200 bg-white p-6 text-inherit shadow-[0_24px_64px_-24px_#3d211a45] ring-0 sm:p-9 dark:border-stone-700 dark:bg-[#211b18] dark:shadow-[0_24px_64px_-24px_#000a]">
                    <CardHeader className="justify-items-center px-0">
                        <div className="grid size-24 place-items-center rounded-[1.5rem] border border-[#f5d9d0] bg-[#fff2ed] shadow-sm dark:border-[#674136] dark:bg-[#38241e]">
                            <img alt="PhotoKiosk" height={64} src="/logo.svg" width={64} />
                        </div>
                    </CardHeader>

                    <CardContent className="px-0">
                        <Form
                            action="/admin/login"
                            aria-label="Admin sign in"
                            className="grid gap-5"
                            disableWhileProcessing
                            method="post"
                            onStart={() => setShowPassword(false)}
                            resetOnError={['password']}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid gap-2">
                                        <Label className="leading-5 font-semibold" htmlFor="email">
                                            Email address
                                        </Label>
                                        <div className="relative">
                                            <Mail aria-hidden="true" className={fieldIconClassName} />
                                            <Input
                                                aria-describedby={errors.email ? 'email-error' : undefined}
                                                aria-invalid={Boolean(errors.email)}
                                                autoCapitalize="none"
                                                autoComplete="username"
                                                className={inputClassName}
                                                id="email"
                                                maxLength={255}
                                                name="email"
                                                placeholder="you@example.com"
                                                required
                                                spellCheck={false}
                                                type="email"
                                            />
                                        </div>
                                        {errors.email && (
                                            <p className={errorClassName} id="email-error" role="alert">
                                                {errors.email}
                                            </p>
                                        )}
                                    </div>

                                    <div className="grid gap-2">
                                        <Label className="leading-5 font-semibold" htmlFor="password">
                                            Password
                                        </Label>
                                        <div className="relative">
                                            <LockKeyhole aria-hidden="true" className={fieldIconClassName} />
                                            <Input
                                                aria-describedby={errors.password ? 'password-error' : undefined}
                                                aria-invalid={Boolean(errors.password)}
                                                autoCapitalize="none"
                                                autoComplete="current-password"
                                                className={`${inputClassName} pr-14`}
                                                id="password"
                                                name="password"
                                                required
                                                spellCheck={false}
                                                type={showPassword ? 'text' : 'password'}
                                            />
                                            <Button
                                                aria-controls="password"
                                                aria-label={showPassword ? 'Hide password' : 'Show password'}
                                                className="absolute top-0.5 right-0.5 size-11 cursor-pointer rounded-lg text-stone-600 hover:bg-stone-200/70 hover:text-stone-950 focus-visible:ring-[#ba412b]/45 dark:text-stone-300 dark:hover:bg-stone-700/70 dark:hover:text-white dark:focus-visible:ring-[#ff927a]/50"
                                                onClick={() => setShowPassword((visible) => !visible)}
                                                size="icon"
                                                type="button"
                                                variant="ghost"
                                            >
                                                {showPassword ? (
                                                    <EyeOff aria-hidden="true" />
                                                ) : (
                                                    <Eye aria-hidden="true" />
                                                )}
                                            </Button>
                                        </div>
                                        {errors.password && (
                                            <p className={errorClassName} id="password-error" role="alert">
                                                {errors.password}
                                            </p>
                                        )}
                                    </div>

                                    <div className="grid gap-3 pt-1">
                                        <Button
                                            className="h-12 rounded-xl bg-[#b93825] text-[0.9375rem] font-semibold text-white hover:bg-[#9f2e1e] enabled:cursor-pointer disabled:bg-[#f5dfd7] disabled:text-[#874635] disabled:opacity-100 dark:disabled:bg-[#492c24] dark:disabled:text-[#e9ada0]"
                                            disabled={processing}
                                            type="submit"
                                        >
                                            {processing ? 'Signing in…' : 'Sign in'}
                                        </Button>
                                        {errors.credentials && (
                                            <p className={`${errorClassName} text-center`} role="alert">
                                                {errors.credentials}
                                            </p>
                                        )}
                                    </div>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </main>
        </>
    );
}
