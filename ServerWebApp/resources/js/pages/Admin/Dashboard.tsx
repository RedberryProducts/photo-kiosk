import { Form, Head, Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';

export default function Dashboard() {
    return (
        <>
            <Head title="Admin dashboard" />

            <main className="grid min-h-dvh place-items-center bg-[#f8f5f2] px-4 py-10 dark:bg-[#161210]">
                <Card className="w-full max-w-[26rem] gap-8 rounded-[1.75rem] border border-stone-200 bg-white p-6 shadow-lg ring-0 sm:p-9 dark:border-stone-700 dark:bg-[#211b18]">
                    <CardHeader className="justify-items-center gap-4 px-0 text-center">
                        <img alt="PhotoKiosk" height={64} src="/logo.svg" width={64} />
                        <h1 className="text-2xl font-semibold tracking-tight">Admin dashboard</h1>
                    </CardHeader>

                    <CardContent className="grid gap-3 px-0">
                        <Button asChild className="h-12 w-full rounded-xl">
                            <Link href="/admin/kiosks">Kiosks</Link>
                        </Button>
                        <Form action="/admin/logout" method="post">
                            {({ processing }) => (
                                <Button
                                    className="h-12 w-full rounded-xl"
                                    disabled={processing}
                                    type="submit"
                                    variant="outline"
                                >
                                    {processing ? 'Signing out…' : 'Sign out'}
                                </Button>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </main>
        </>
    );
}
