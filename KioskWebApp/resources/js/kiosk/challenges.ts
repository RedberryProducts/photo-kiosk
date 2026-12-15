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
