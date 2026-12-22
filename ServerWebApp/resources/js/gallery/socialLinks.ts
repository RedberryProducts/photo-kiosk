export type SocialLink = {
    name: string;
    url: string;
};

export function socialLinks(pageUrl: string): SocialLink[] {
    const link = encodeURIComponent(pageUrl);

    return [
        { name: 'WhatsApp', url: `https://wa.me/?text=${link}` },
        { name: 'Telegram', url: `https://t.me/share/url?url=${link}` },
        { name: 'X', url: `https://twitter.com/intent/tweet?url=${link}` },
        { name: 'Facebook', url: `https://www.facebook.com/sharer/sharer.php?u=${link}` },
    ];
}
