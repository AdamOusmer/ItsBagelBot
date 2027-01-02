// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

let typedText = "";
const targetWord = "bagel";
document.addEventListener("keydown", (e) => {
    if (e.key.length !== 1) return;

    typedText += e.key.toLowerCase();

    if (typedText.length > targetWord.length) {
        typedText = typedText.slice(-targetWord.length);
    }

    if (typedText === targetWord) {
        rainBagels();
    }
});

document.addEventListener("astro:before-preparation", cleanupBagelMode);

function cleanupBagelMode() {
    typedText = "";
    document.querySelectorAll(".bagel-drop").forEach((el) => el.remove());
}

function rainBagels() {
    const numBagels = 30;
    for (let i = 0; i < numBagels; i++) {
        setTimeout(() => {
            const bagel = document.createElement("div");
            bagel.classList.add("bagel-drop");
            bagel.innerText = "🥯";

            bagel.style.left = Math.random() * 100 + "vw";

            const duration = 2 + Math.random() * 2;
            bagel.style.animationDuration = `${duration}s`;

            const size = 1.5 + Math.random() * 2;
            bagel.style.fontSize = `${size}rem`;

            document.body.appendChild(bagel);

            setTimeout(() => {
                bagel.remove();
            }, duration * 1000);
        }, i * 100);
    }
}
