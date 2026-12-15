export const CHALLENGES: readonly string[] = [
    'SHOW ME YOUR BEST SHOCKED FACE!',
    'YOUR “I JUST QUIT MY JOB” FACE.',
    'YOU JUST WON THE LOTTERY!',
    'ACCEPT YOUR OSCAR. GO!',
    'FIRST DAY AS A ROCK STAR!',
    'YOUR NAME IS ON THE BILLBOARD!',
    'SIGN YOUR FIRST AUTOGRAPH!',
    'THE CROWD CHANTS YOUR NAME!',
    'YOU JUST GOT THE CALLBACK!',
    'STRIKE YOUR MOVIE POSTER POSE!',
];

export function nextChallengeIndex(current: number, count: number, random: () => number = Math.random): number {
    if (count <= 1) {
        return 0;
    }

    // Pick among the other count - 1 prompts, then skip over the current one.
    const pick = Math.floor(random() * (count - 1));

    return pick >= current ? pick + 1 : pick;
}

// The design sets the prompt on two lines; break at the word gap that makes the longer line shortest.
export function splitInTwoLines(prompt: string): string[] {
    const words = prompt.split(' ');
    let best: string[] = [prompt];
    let bestLength = Infinity;

    for (let i = 1; i < words.length; i++) {
        const lines = [words.slice(0, i).join(' '), words.slice(i).join(' ')];
        const longest = Math.max(lines[0].length, lines[1].length);

        if (longest < bestLength) {
            best = lines;
            bestLength = longest;
        }
    }

    return best;
}
