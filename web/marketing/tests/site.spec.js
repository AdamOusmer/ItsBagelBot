// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { test, expect } from '@playwright/test';
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const CHANGELOG_DIR = fileURLToPath(new URL('../src/content/changelog', import.meta.url));
const PRERELEASE_RANK = { alpha: 0, beta: 1, prerelease: 2 };

function versionKey(version) {
    const [core, pre] = version.replace(/^v/, '').split('-');
    const parts = core.split('.').map(Number);
    return [...parts, pre ? PRERELEASE_RANK[pre] ?? 3 : 4];
}

function releasesNewestFirst() {
    return readdirSync(CHANGELOG_DIR)
        .filter((f) => f.endsWith('.json'))
        .map((f) => JSON.parse(readFileSync(`${CHANGELOG_DIR}/${f}`, 'utf8')))
        .sort((a, b) => {
            const [x, y] = [versionKey(b.version), versionKey(a.version)];
            for (let i = 0; i < Math.max(x.length, y.length); i += 1) {
                if ((x[i] ?? 0) !== (y[i] ?? 0)) return (x[i] ?? 0) - (y[i] ?? 0);
            }
            return 0;
        });
}

test.describe('ItsBagelBot site', () => {
    async function jumpDown(page) {
        await page.waitForFunction(() => {
            if (window.scrollY > 500) return true;
            const maxScroll = Math.max(0, document.documentElement.scrollHeight - window.innerHeight);
            const target = Math.min(Math.max(window.innerHeight * 1.4, 700), maxScroll);
            window.__lenis?.scrollTo?.(target, { immediate: true, force: true });
            window.scrollTo({ top: target, behavior: 'instant' });
            return false;
        }, null, { polling: 100 });
    }

    async function expectPageTop(page) {
        await page.waitForFunction(() => {
            const lenis = window.__lenis;
            const scrollPositions = [window.scrollY, lenis?.scroll, lenis?.targetScroll, history.state?.scrollY];
            const numericOrZero = (value) => typeof value === 'number' ? value : 0;
            return Math.max(...scrollPositions.map(numericOrZero)) < 2;
        });
        await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    }

    test('reduced motion keeps the hero still', async ({ page }) => {
        await page.emulateMedia({ reducedMotion: 'reduce' });
        await page.goto('/');
        await expect(page.locator('.hero .live-bolota')).toHaveCount(3);
        await expect(page.locator('.hero [data-mo-live]')).toHaveCount(0);

        await expect(page.locator('.hero .material')).toHaveCSS('animation-name', 'none');
        const portrait = page.locator('.hero .portrait');
        await expect(portrait.locator('.mascot').first()).toHaveCSS('animation-name', 'none');
        for (const layer of ['.header-sky', '.sky', '.aurora']) {
            const light = page.locator(`.hero ${layer}`);
            await expect(light).toBeVisible();
            await expect.poll(() => light.evaluate(el => el.getAnimations({ subtree: true }).length)).toBe(0);
        }
        for (const section of ['#spotify', '#quiet-work', '#safety-layers']) {
            const target = page.locator(section);
            await target.scrollIntoViewIfNeeded();
            await expect.poll(() => target.evaluate(el => el.getAnimations({ subtree: true }).length)).toBe(0);
        }
    });

    test('Spotify shows the request and animates the record without playing audio', async ({ page }) => {
        await page.goto('/');
        const spotify = page.locator('#spotify');
        const record = spotify.locator('.listening');
        const heading = spotify.getByRole('heading', { level: 2, name: 'Spotify song requests, run by chat.', exact: true });
        const logo = heading.getByRole('img', { name: 'Spotify', exact: true });
        await expect(logo).toBeVisible();
        await expect.poll(() => logo.evaluate(image => image.naturalWidth)).toBeGreaterThan(0);
        await expect(spotify.locator('audio')).toHaveCount(0);
        await expect(spotify.getByRole('button')).toHaveCount(0);
        await record.scrollIntoViewIfNeeded();
        await expect(record.locator('.dj')).toHaveAttribute('data-mo-live', '');
        await expect(spotify.getByText('!sr', { exact: true })).toBeVisible();
        await expect(spotify.locator('.record .widget:visible').first()).toContainText('Afterglow');
        await expect(record.locator('.grooves')).not.toHaveCSS('animation-name', 'none');
    });

    test('Spotify cycles through the available overlay styles', async ({ page }) => {
        await page.goto('/');
        const sample = page.locator('#spotify .song-overlays');
        await sample.locator('.scene').scrollIntoViewIfNeeded();
        for (const style of ['strip', 'deck', 'glass']) {
            await expect(sample.getByRole('radio', { checked: true })).toHaveAttribute('value', style, { timeout: 8000 });
            await expect(sample.locator(`.variant.${style}`)).toHaveCSS('opacity', '1');
        }
    });

    test('Spotify overlay selection updates the inline sample', async ({ page }) => {
        await page.goto('/#spotify');
        const sample = page.locator('#spotify .song-overlays');
        await expect(sample.locator('.controls').getByRole('link')).toHaveCount(0);
        const styles = sample.getByRole('radio');
        await styles.first().focus();
        for (const style of ['glass', 'strip', 'deck']) {
            await expect(sample.getByRole('radio', { checked: true })).toHaveAttribute('value', style);
            await expect(sample.locator(`.variant.${style}`)).toHaveCSS('opacity', '1');
            await page.keyboard.press('ArrowRight');
        }
        await expect(sample.locator('.variant.glass')).toHaveCSS('opacity', '1');
        await sample.getByRole('radio', { name: 'Deck' }).click();
        await expect(sample.locator('.variant.deck')).toHaveCSS('opacity', '1');
    });

    test('setup details stay readable before and after scrolling into view', async ({ page }) => {
        await page.goto('/');
        const steps = page.locator('#how');
        const details = steps.locator('.step__receipt');
        const expected = ['oauth ✓ · scopes ✓ · 1.2s', 'modules: 6 active', 'itsbagelbot joined #your_channel'];
        await expect(details).toHaveText(expected);
        await steps.scrollIntoViewIfNeeded();
        await expect(details).toHaveText(expected);
    });

    test('homepage links wrap their labels and keep game commands aligned', async ({ page }) => {
        await page.setViewportSize({ width: 1440, height: 900 });
        await page.emulateMedia({ reducedMotion: 'reduce' });
        await page.goto('/');
        await page.evaluate(() => document.fonts.ready);

        const targets = [
            '#quiet-work a[href="/viewer-queue/"]',
            '#enc-section .story-link',
            '#integrations a[href="/mcsr-ranked-stats/"]',
        ];
        for (const selector of targets) {
            const link = page.locator(selector);
            await link.scrollIntoViewIfNeeded();
            const padding = await link.evaluate(anchor => {
                const range = document.createRange();
                range.selectNodeContents(anchor.querySelector('bb-fit'));
                const label = range.getBoundingClientRect();
                const box = anchor.getBoundingClientRect();
                return { extraWidth: box.width - label.width, top: label.top - box.top };
            });
            expect(padding.extraWidth, selector).toBeLessThan(4);
            expect(padding.top, selector).toBeLessThan(16);
        }

        const commands = page.locator('#integrations .command');
        const tops = await commands.evaluateAll(items => items.map(item => item.getBoundingClientRect().top));
        expect(Math.max(...tops) - Math.min(...tops)).toBeLessThan(1);
    });

    test('home renders hero + Act II sections', async ({ page }) => {
        await page.goto('/');

        await expect(page.locator('.hero h1')).toHaveText('Your free all-in-one Twitch bot.');
        const features = /Spotify.*Valorant.*MCSR/;
        await expect(page.locator('.hero .summary')).toHaveText(features);
        await expect(page.locator('.hero .listening')).toHaveCount(0);

        await expect(page).toHaveTitle(features);
        await expect(page.locator('meta[name="description"]')).toHaveAttribute('content', features);

        const mascots = page.locator('.hero .live-bolota');
        await expect(mascots).toHaveCount(3);
        for (const mascot of await mascots.all()) {
            await expect(mascot).toBeVisible();
            await expect(mascot).toHaveAttribute('data-mo-live', '');
        }
        await expect(page.locator('.hero .announcement')).toHaveText('Fresh out of beta. v1.0.0 is here.');

        await expect(page.locator('#enc-section')).toHaveCount(1);

        await expect(page.locator('.hero .header-sky .bb-light-field')).toHaveCount(1);
        await expect(page.locator('.hero .aurora .bb-light-field')).toHaveCount(0);
        await expect(page.locator('.hero .fold .dust').first()).toHaveCSS('animation-name', 'fall');
        await expect(page.locator('.hero .bb-link__arrow, .stories .bb-link__arrow, .stories .fcard__go')).toHaveCount(0);
        const mcsr = page.locator('#integrations a[href="/mcsr-ranked-stats/"]');
        await expect(mcsr).toContainText('MCSR Ranked');
        await expect(mcsr).toContainText('!elo');
        const podium = page.locator('#integrations .podium');
        await podium.scrollIntoViewIfNeeded();
        await expect(podium.locator('[data-mo-live]')).toHaveCount(3);
        const exchange = page.locator('#integrations .exchange');
        await expect(exchange).toContainText('!elo Feinberg');
        await expect(exchange).toContainText('1650 elo');
        await expect(page.locator('#integrations .games-list a')).toHaveCount(5);
        await expect(page.locator('#playground')).toHaveCount(0);
        await expect(page.locator('.stories > section').first()).toHaveId('spotify');

        const quiet = page.locator('#quiet-work');
        await expect(quiet).toContainText('The things it handles while you stream.');
        const tools = [
            ['govee', 'Govee Lights', "Your lights, chat's remote."],
            ['command-builder', 'Command Builder', 'It greets your regulars by name.'],
            ['viewer-queue', 'Viewer queue', 'Your chat lines up to play.'],
            ['giveaways', 'Giveaways', 'Every entry gets the same odds.'],
        ];
        for (const [path, name, description] of tools) {
            await expect(quiet.getByRole('link', { name })).toHaveAttribute('href', `/${path}/`);
            await expect(quiet.getByText(description)).toBeVisible();
        }

        const safety = page.locator('#safety-layers');
        await expect(safety.getByText('followers.example/boost')).toBeVisible();
        await expect(safety.getByText(/removed · link spam/)).toBeVisible();
        await safety.locator('.scene').scrollIntoViewIfNeeded();
        await expect(safety.locator('[data-mo-live]')).toHaveCount(2);
        await expect(page.locator('#quiet-work, #safety-layers').getByRole('radio')).toHaveCount(0);

        const how = page.locator('#how');
        await expect(how.locator('.step')).toHaveCount(3);
        for (const step of ['Connect your channel.', 'Make it yours.', 'Go live, and breathe.']) {
            await expect(how).toContainText(step);
        }

        await expect(page.locator('#letter')).toHaveCount(0);
        await expect(page.locator('.finale')).toContainText('tomorrow');

        const about = page.locator('#about');
        await expect(about).toContainText('ItsMavey');
        const ignLinks = about.locator('a[href="https://namemc.com/profile/ItsMavey"]');
        await expect(ignLinks).toHaveCount(2);
    });

    test('Add to Twitch starts dashboard OAuth, not the console origin', async ({ page }) => {
        await page.goto('/');
        await expect(page.locator('.bb-nav a.bb-nav__cta')).toHaveAttribute(
            'href',
            'https://dashboard.itsbagelbot.com/auth/login?via=direct'
        );
        await expect(page.locator('.finale__actions a').first()).toHaveAttribute(
            'href',
            'https://dashboard.itsbagelbot.com/auth/login?via=direct'
        );

        await page.goto('/fr/');
        await expect(page.locator('.bb-nav a.bb-nav__cta')).toHaveAttribute(
            'href',
            'https://dashboard.itsbagelbot.com/auth/login?lang=fr&via=direct'
        );
    });

    test('sign-in links carry the landing source without browser storage', async ({ page }) => {
        await page.goto('/?utm_source=chatgpt.com');
        await expect(page.locator('.bb-nav a.bb-nav__cta')).toHaveAttribute(
            'href',
            'https://dashboard.itsbagelbot.com/auth/login?via=chatgpt'
        );
        await page.goto('/', { referer: 'https://www.google.com/' });
        await expect(page.locator('.bb-nav a.bb-nav__cta')).toHaveAttribute(
            'href',
            'https://dashboard.itsbagelbot.com/auth/login?via=google'
        );
        expect(await page.evaluate(() => [document.cookie, localStorage.length, sessionStorage.length])).toEqual(['', 0, 0]);
    });

    test('pricing renders free-first tiers, oath, donations, and faq', async ({ page }) => {
        await page.goto('/pricing');

        await expect(page.locator('h1')).toContainText('Pricing');

        const tiers = page.locator('.tiers').getByRole('region');
        await expect(tiers).toHaveCount(3);
        await expect(tiers.nth(0)).toContainText('Free');
        await expect(tiers.nth(1)).toContainText('Premium');
        await expect(tiers.nth(2)).toContainText('Enterprise');

        const premium = page.getByRole('heading', { level: 2, name: 'Premium', exact: true });
        await expect(premium.locator('svg[aria-hidden="true"]')).toBeVisible();
        await expect(tiers.nth(1)).toContainText('priority support and early access');
        await expect(tiers.nth(1).locator('.tier__price')).toContainText('$7 CAD per month + tax');
        await expect(tiers.nth(1)).toContainText('Get Premium');
        await expect(tiers.first().locator('.oath')).toContainText('No card needed');

        await expect(tiers.first().getByText('Support by email')).toBeVisible();
        await expect(tiers.nth(1).getByText('Premium voice for alerts (Beta)')).toBeVisible();

        const donate = page.locator('.donate');
        await expect(donate).toContainText('Donations keep the free plan free.');
        await expect(donate.locator('svg.live-bolota')).toHaveCount(3);
        await expect(donate.locator('a[href="https://ko-fi.com/Q8P121QNHK"]')).toBeVisible();

        await expect(page.locator('.faq__lane')).toHaveCount(5);
        await expect(page.locator('details')).toHaveCount(0);

        await expect(page.getByText('not the same as open source')).toHaveCount(1);
    });

    test('rain falls on both sides of the shelter', async ({ page }) => {
        await page.goto('/#safety-layers');
        const scene = page.locator('#safety-layers .umbrella');
        await scene.scrollIntoViewIfNeeded();
        const sides = await scene.evaluate(svg => {
            const canopy = svg.querySelector('[fill="url(#canopy)"]').getBoundingClientRect();
            const drops = Array.from(svg.querySelectorAll('.drop'), drop => drop.getBoundingClientRect());
            return [
                drops.some(rect => rect.right < canopy.left),
                drops.some(rect => rect.left > canopy.right),
            ];
        });
        expect(sides).toEqual([true, true]);
    });

    test('contact shows Discord, support, the live status and the socials', async ({ page }) => {
        await page.route('https://status.itsbagelbot.com/**', (route) =>
            route.fulfill({ json: { data: { attributes: { aggregate_state: 'degraded' } } } }),
        );
        await page.goto('/contact');

        await expect(page.locator('h1')).toContainText('Talk to a human.');
        await expect(page.locator('.lane')).toHaveCount(2);
        for (const href of ['https://discord.gg/SZ2remwSDv', 'mailto:support@itsbagelbot.com']) {
            await expect(page.locator(`.lane a[href="${href}"]`)).toBeVisible();
        }

        const status = page.locator('.contact-status');
        await expect(status).toHaveClass(/is-degraded/);
        await expect(status).toContainText('Some services are degraded.');

        await expect(page.locator('.social')).toHaveCount(4);
    });

    test('changelog lists tagged releases ordered by version', async ({ page }) => {
        await page.goto('/changelog');

        await expect(page.locator('.bb-page-hero__title')).toContainText("What's new.");
        const releases = releasesNewestFirst();
        const items = page.locator('.clog__item');
        await expect(items).toHaveCount(releases.length);

        for (const [i, release] of releases.entries()) {
            await expect(items.nth(i).locator('.clog__ver')).toHaveText(release.version);
        }

        const newest = releases[0];
        const title = newest.title.en ?? newest.title;
        const highlights = newest.highlights.en ?? newest.highlights;
        await expect(items.first()).toContainText(title);
        await expect(items.first().locator(`.rtag--${newest.tag}`)).toHaveCount(1);
        await expect(items.first().locator('.clog__highlights li')).toHaveCount(highlights.length);
        await expect(items.first()).toContainText(highlights[0]);
        await expect(items.first().locator(`a[href="${newest.github}"]`)).toHaveCount(1);

        const importer = items.filter({ hasText: 'Import wizard v1' });
        await expect(importer.locator('.clog__ver')).toHaveText('v0.1.2-beta');
        await expect(importer).toContainText('StreamElements, Moobot and Streamlabs Chatbot');
        await expect(items.filter({ hasText: 'Import from Nightbot' }).locator('.clog__ver')).toHaveText('v0.1.4-beta');

        await expect(items.last().locator('.rtag--alpha')).toHaveCount(1);

        await expect(page.locator('footer a.bb-nav-link[href="/changelog/"]')).toHaveCount(1);

        await page.goto('/fr/changelog');
        await expect(page.locator('.bb-page-hero__title')).toContainText('Quoi de neuf.');
        await expect(page.locator('.clog__item').first()).toContainText(newest.title.fr ?? title);
        await expect(page.locator('.rtag--beta').first()).toContainText('Bêta');
        await expect(page.locator('.clog__item').filter({ hasText: "Assistant d'import v1" })).toContainText(
            'StreamElements, Moobot et Streamlabs Chatbot'
        );
        await expect(page.locator('.bb-lang-switch a[hreflang="en"]').first()).toHaveAttribute('href', '/changelog/');
    });

    test('changelog version pages are noindex but reachable from the index', async ({ page }) => {
        const newest = releasesNewestFirst()[0];
        await page.goto('/changelog');
        await expect(page.locator(`a.clog__ver[href="/changelog/${newest.version}/"]`)).toHaveCount(1);

        await page.goto(`/changelog/${newest.version}/`);
        await expect(page.locator('head meta[name="robots"]')).toHaveAttribute('content', 'noindex, follow');

        await page.goto('/changelog');
        await expect(page.locator('head meta[name="robots"]')).toHaveAttribute('content', /^index/);
    });

    test('production assets referenced by the document are emitted', async ({ page, request }) => {
        await page.goto('/');

        await expect(page.locator('link[rel="icon"][type="image/svg+xml"]')).toHaveCount(0);
        const favicon = await page.locator('link[rel="icon"][sizes="32x32"]').getAttribute('href');
        expect(favicon).toBe('/favicon-32x32.png?v=bot-2');
        const response = await request.get(favicon);
        expect(response.ok()).toBeTruthy();

        for (const [path, aiDoc] of [
            ['/guides/spotify-song-requests', 'https://ai.itsbagelbot.com/spotify/setup.md'],
            ['/guides/govee-lights', 'https://ai.itsbagelbot.com/govee/setup.md'],
            ['/guides/premium-voice', 'https://ai.itsbagelbot.com/features/premium-voice.md'],
            ['/guides/setup-errors', 'https://ai.itsbagelbot.com/llms.txt'],
            ['/song-requests', 'https://ai.itsbagelbot.com/spotify/setup.md'],
            ['/govee', 'https://ai.itsbagelbot.com/govee/setup.md'],
        ]) {
            for (const lang of ['', '/fr']) {
                await page.goto(`${lang}${path}`);
                await expect(page.locator(`head link[rel="describedby"][type="text/markdown"][href="${aiDoc}"]`)).toHaveCount(1);
                await expect(page.locator('head link[rel="describedby"][href="https://ai.itsbagelbot.com/llms.txt"]')).toHaveCount(1);
            }
        }

        await page.goto('/valorant-stats');
        await expect(page.locator('head link[rel="describedby"][href="https://ai.itsbagelbot.com/features/valorant.md"]')).toHaveCount(1);
        await expect(page.locator('a[href="/guides/modules/"]').last()).toBeVisible();

        await page.goto('/pricing');
        await expect(page.locator('head link[rel="describedby"][type="text/markdown"]')).toHaveCount(2);
        await expect(page.locator('head link[rel="describedby"][href="https://ai.itsbagelbot.com/product.md"]')).toHaveCount(1);
        const graph = JSON.parse(await page.locator('head script[type="application/ld+json"]').textContent())['@graph'];
        const app = graph.find((node) => node['@type'] === 'SoftwareApplication');
        expect(app.subjectOf.url).toBe('https://ai.itsbagelbot.com/product.md');
        expect(app.featureList.join(' ')).not.toContain('Polls');
        expect(app.description).toBe(graph.find((node) => node['@type'] === 'Organization').description);
    });

    test('every guide is indexable with hreflang in every locale', async ({ page, request }) => {
        const slugs = ['commands', 'counters', 'data-sources', 'getting-started', 'govee-lights', 'modules', 'premium-voice', 'setup-errors', 'share-access', 'spotify-song-requests'];
        for (const locale of ['de', 'es', 'fr', 'pt-br', 'ru']) {
            for (const slug of slugs) {
                await page.goto(`/${locale}/guides/${slug}`);
                const robots = await page.locator('head meta[name="robots"]').getAttribute('content');
                expect(robots, `${locale}/${slug}`).not.toMatch(/noindex/);
            }
        }

        await page.goto('/de/guides/getting-started');
        await expect(page.locator('head link[rel="alternate"][hreflang]')).toHaveCount(7);
        const deGraph = JSON.parse(await page.locator('head script[type="application/ld+json"]').textContent())['@graph'];
        expect(deGraph.find((node) => node['@type'] === 'TechArticle').inLanguage).toBe('de');

        await page.goto('/de/guides/modules');
        await expect(page.locator('head meta[name="robots"]')).toHaveAttribute('content', /^index/);
        await expect(page.locator('head link[rel="alternate"][hreflang]')).toHaveCount(7);
        const modulesGraph = JSON.parse(await page.locator('head script[type="application/ld+json"]').textContent())['@graph'];
        expect(modulesGraph.find((node) => node['@type'] === 'TechArticle').inLanguage).toBe('de');

        await page.goto('/de/guides/premium-voice');
        await expect(page.locator('head link[rel="alternate"][hreflang]')).toHaveCount(7);
        await expect(page.locator('#allowance tbody td:nth-child(2)')).toHaveText(['60', '60', '30', '120']);

        const sitemap = await (await request.get('/sitemap-0.xml')).text();
        expect(sitemap).toContain('<loc>https://itsbagelbot.com/de/guides/getting-started/</loc>');
        expect(sitemap).toContain('<loc>https://itsbagelbot.com/de/guides/modules/</loc>');
    });

    test('legal pages render with summary, lanes, and copy intact', async ({ page }) => {
        await page.goto('/privacy');
        await expect(page.locator('.lshell__title')).toContainText('Privacy Policy');
        await expect(page.locator('body')).toContainText('Data We Collect');
        await expect(page.locator('.lshell__short-item')).toHaveCount(11);
        await expect(page.locator('.lshell__lane')).toHaveCount(11);
        await expect(page.locator('.lshell__short-label')).toContainText('The short version');

        await page.goto('/terms');
        await expect(page.locator('.lshell__title')).toContainText('Terms of Service');
        await expect(page.locator('body')).toContainText('Acceptable Use');
        await expect(page.locator('body')).toContainText('Source Available License');
        await expect(page.locator('body')).toContainText('Third-Party Games and Trademarks');
        await expect(page.locator('.lshell__short-item')).toHaveCount(12);
    });

    test('active nav route is marked', async ({ page }) => {
        await page.goto('/pricing');
        await expect(page.locator('.bb-nav__links a.bb-nav-link[href="/pricing/"][aria-current="page"]')).toHaveCount(1);
    });

    test('client route changes start at the top and back returns to the left position', async ({ page }) => {
        await page.goto('/');
        await jumpDown(page);

        await page.locator('.bb-nav__links a.bb-nav-link[href="/pricing/"]').click();
        await expect(page).toHaveURL(/\/pricing\/?$/);
        await expectPageTop(page);

        await jumpDown(page);
        const left = await page.evaluate(() => Math.round(window.scrollY));
        await page.locator('.bb-nav__links a.bb-nav-link[href="/contact/"]').click();
        await expect(page).toHaveURL(/\/contact\/?$/);
        await expectPageTop(page);

        await page.goBack();
        await expect(page).toHaveURL(/\/pricing\/?$/);
        await expect.poll(() => page.evaluate(() => {
            const lenis = window.__lenis;
            return [window.scrollY, lenis?.scroll ?? window.scrollY, lenis?.targetScroll ?? window.scrollY].map(Math.round);
        })).toEqual([left, left, left]);

        await page.goForward();
        await expect(page).toHaveURL(/\/contact\/?$/);
        await expect.poll(() => page.evaluate(() => {
            const lenis = window.__lenis;
            return [window.scrollY, lenis?.scroll ?? 0, lenis?.targetScroll ?? 0, history.state?.scrollY ?? 0].map(Math.round);
        })).toEqual([0, 0, 0, 0]);
    });

    test('page hero title shows after client route swaps', async ({ page }) => {
        await page.goto('/');

        await page.locator('.bb-nav__links a.bb-nav-link[href="/pricing/"]').click();
        await expect(page).toHaveURL(/\/pricing\/?$/);

        const title = page.getByRole('heading', { level: 1, name: 'Pricing' });
        await expect(title).toContainText('Pricing', { timeout: 3000 });
        await expect(title).toBeVisible();
        await expect(title).toHaveCSS('opacity', '1');
        await expect(title.locator('bb-fit')).toHaveCSS('opacity', '1');
    });
});

test.describe('reduced motion', () => {
    test.use({ reducedMotion: 'reduce' });

    test('reveal content is visible without motion', async ({ page }) => {
        await page.goto('/pricing');
        const tier = page.locator('.tiers').getByRole('region').first();
        await expect(tier).toBeVisible();
        await expect(tier).toHaveCSS('opacity', '1');
    });
});

test.describe('guides & command builder', () => {
    test('guides hub lists the guides and the builder tool', async ({ page }) => {
        await page.goto('/guides');

        await expect(page.locator('.bb-page-hero__title')).toContainText('Learn the bot.');
        expect(await page.locator('.gcard').evaluateAll((cards) => cards.map((card) => card.getAttribute('href')))).toEqual([
            '/guides/getting-started/', '/guides/commands/', '/guides/data-sources/',
            '/guides/modules/', '/guides/counters/', '/guides/spotify-song-requests/',
            '/guides/govee-lights/', '/guides/share-access/', '/guides/premium-voice/', '/guides/setup-errors/'
        ]);
        await expect(page.locator('.gcard').first()).toHaveAttribute('href', '/guides/getting-started/');
        await expect(page.locator('.gcard').nth(2)).toHaveAttribute('href', '/guides/data-sources/');
        await expect(page.locator('.ghub__tool')).toHaveAttribute('href', '/command-builder');
        await expect(page.locator('.ghub__compare a[href="/vs/"]')).toHaveAccessibleName('All comparisons');

        await expect(page.locator('.bb-nav__links a.bb-nav-link[href="/guides/"]')).toHaveAttribute('aria-current', 'page');
    });

    test('guide pages render sections, visuals, and pager', async ({ page }) => {
        await page.goto('/guides/commands');

        await expect(page.locator('.gshell__hub')).toHaveAccessibleName('All guides');
        await expect(page.locator('.gshell__content .bb-prose')).toHaveCount(6);

        await expect(page.locator('.cmock__win').first()).toBeVisible();
        await expect(page.locator('.dframe__win')).toHaveCount(1);
        await expect(page.locator('#variables code').first()).toContainText('{user}');
        await expect(page.locator('#variables a[href="/guides/variables"]')).toHaveCount(2);

        await expect(page.locator('.gshell__pager-card')).toHaveCount(2);
        await expect(page.locator('.gshell__pager-card--next')).toHaveAttribute('href', '/guides/data-sources/');
    });

    test('data sources guide teaches the path with a live picker', async ({ page }) => {
        await page.goto('/guides/data-sources');

        await expect(page.locator('.gshell__content .bb-prose')).toHaveCount(7);
        await expect(page.locator('.dframe__win')).toHaveCount(2);

        const picker = page.locator('.gpath');
        await picker.locator('.gpath-tree button:not([disabled])').first().click();
        await expect(picker.locator('.gpath-token')).toContainText('{urlfetch:');

        const outcomes = page.locator('.gout');
        await outcomes.getByRole('radio').nth(2).click();
        await expect(outcomes.locator('.chat-line--go-line')).toContainText('It is °C in Montreal right now.');
    });

    test('module catalog filters by category', async ({ page }) => {
        await page.goto('/guides/modules');
        const catalog = page.locator('.mcat');

        await expect(catalog.locator('.mcat__cell')).toHaveCount(23);
        await expect(catalog.locator('.mcat__cell', { hasText: 'Song Requests' })).toHaveCount(1);
        await expect(catalog.locator('.mcat__cell', { hasText: 'Govee Lights' })).toHaveCount(1);
        const stats = catalog.locator('.mcat-chip', { hasText: 'Stats' });
        await stats.click();
        await expect(stats).toHaveAttribute('aria-pressed', 'true');
        await expect(catalog.locator('.mcat__cell:visible')).toHaveCount(5);
    });

    test('guide counter props drive replies and checklist values survive reload', async ({ page }) => {
        await page.goto('/guides/counters');
        const counter = page.locator('.gcplay');
        const reply = counter.locator('.chat-line--token-reply');
        const initial = await reply.textContent();
        const value = Number(initial.match(/\d+/)[0]);
        await counter.locator('.gcplay__action').first().click();
        await expect(reply).toHaveText(initial.replace(/\d+/, String(value + 1)));
        await counter.locator('.gcplay__action').nth(1).click();
        await expect(reply).toHaveText(initial);

        await page.goto('/guides/getting-started');
        const first = page.locator('.gcheck input[type="checkbox"]').first();
        await page.locator('.gcheck .bb-check').first().click();
        await page.reload();
        await expect(first).toBeChecked();
        await page.locator('.gcheck-reset').click();
        await expect(first).not.toBeChecked();
    });

    test('french mirrors pair with english via the language switcher', async ({ page }) => {
        await page.goto('/fr/guides/commands');

        await expect(page.locator('.gshell__hub')).toHaveAccessibleName('Tous les guides');
        await expect(page.locator('.bb-lang-switch a[hreflang="en"]').first()).toHaveAttribute('href', '/guides/commands/');

        await page.goto('/fr/guides/data-sources');
        await expect(page.locator('.gshell__content .bb-prose')).toHaveCount(7);
        await expect(page.locator('.bb-lang-switch a[hreflang="en"]').first()).toHaveAttribute('href', '/guides/data-sources/');

        await page.goto('/guides');
        await expect(page.locator('.bb-lang-switch a[hreflang="fr"]').first()).toHaveAttribute('href', '/fr/guides/');
    });

    test('variables reference lists custom-command variables in one table per group', async ({ page }) => {
        await page.goto('/guides/variables');

        const groups = page.locator('section.vref-group');
        await expect(groups).toHaveCount(5);

        const rows = page.getByRole('row').filter({ has: page.getByRole('cell') });
        const totalRows = await rows.count();
        expect(totalRows).toBeGreaterThan(30);
        await expect(page.locator('details')).toHaveCount(0);
        await expect(page.locator('[data-vref-search]')).toHaveCount(0);

        await expect(page.locator('tr#reward')).toHaveCount(0);
        await expect(page.locator('tr#input')).toHaveCount(0);
        await expect(page.locator('tr#tier')).toHaveCount(0);
    });

    test('#positional deep-links straight to that row, extra forms and all', async ({ page }) => {
        await page.goto('/guides/variables#positional');

        const entry = page.locator('tr#positional');
        await expect(entry).toBeInViewport();
        expect(await page.evaluate(() => window.scrollY)).toBeGreaterThan(0);

        await expect(page.locator('tr#positional-2')).toHaveCount(1);
        await expect(page.locator('tr#positional-3')).toHaveCount(1);
        await expect(page.locator('tr#positional-4')).toHaveCount(1);
    });

    test('french variables reference localizes group labels, headers and copy', async ({ page }) => {
        await page.goto('/fr/guides/variables');

        await expect(page.locator('h2', { hasText: 'Qui' })).toBeVisible();
        await expect(page.locator('th', { hasText: 'Signifie' }).first()).toBeVisible();
        await expect(page.locator('tr#followage td').nth(1)).toContainText('Followage');
    });

    test('builder composes a command end to end', async ({ page }) => {
        await page.goto('/command-builder');
        await expect(page.locator('.cb-output')).not.toBeEmpty();

        const tokens = page.locator('.vars .bb-var-card__token');
        await expect(tokens).toHaveCount(6);
        await expect(tokens.first()).toHaveText('{user}');

        await page.fill('#cb-name', 'greet');
        await page.fill('#cb-template', 'Hello ');
        await page.click('.vars .bb-var-card:first-child');
        await expect(page.locator('.cb-output')).toHaveText('!cmd add greet Hello {user}');
        await expect(page.locator('.cb-chat .bb-chat__msg.bb-chat__reply')).toHaveText('Hello PrincessBarney');
        await expect(page.locator('.cb-chat .bb-chat__msg.bb-chat__reply mark')).toHaveText('PrincessBarney');

        const href = await page.getAttribute('.cb-send', 'href');
        expect(href).toContain('dashboard.itsbagelbot.com/commands?compose=1');
        expect(href).toContain('name=greet');
        expect(href).toContain('perm=everyone');

        await page.fill('#cb-template', 'line one\nline two');
        await expect(page.locator('.copyw')).toBeHidden();
        await expect(page.locator('.send')).toBeVisible();
    });

    test('builder enforces the dashboard caps while typing', async ({ page }) => {
        await page.goto('/command-builder');
        await expect(page.locator('.cb-output')).not.toBeEmpty();

        await page.fill('#cb-template', 'a\nb\nc\nd\ne\nf\ng');
        await expect(page.locator('#cb-template')).toHaveValue('a\nb\nc\nd\ne');
        await page.fill('#cb-template', 'x'.repeat(600));
        const len = await page.inputValue('#cb-template');
        expect(len.length).toBe(500);
    });

    test('french builder mirrors the english one', async ({ page }) => {
        await page.goto('/fr/command-builder');
        await expect(page.locator('.cb-output')).not.toBeEmpty();

        await expect(page.locator('.bb-page-hero__title')).toContainText('Des commandes puissantes.');
        await expect(page.locator('.vars .bb-var-card__token')).toHaveCount(6);
        const href = await page.getAttribute('.cb-send', 'href');
        expect(href).toContain('lang=fr');
    });

    test('builder module mode scopes the palette to the surface', async ({ page }) => {
        await page.goto('/command-builder');
        await expect(page.locator('.cb-output')).not.toBeEmpty();

        await page.getByRole('radio', { name: 'Module message' }).click();
        await page.locator('#cb-surface').click();
        await page.getByRole('option', { name: 'Auto Shoutout', exact: true }).click();

        await expect(page.locator('.vars .bb-var-card__token').first()).toHaveText('{shoutout:raider}');
        await expect(page.locator('.send')).toBeHidden();
        await expect(page.locator('.cb-module-link')).toHaveAttribute(
            'href',
            'https://dashboard.itsbagelbot.com/modules/shoutout'
        );
    });
});
