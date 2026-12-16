# Preserving search visibility when migrating a site

Use this checklist before replacing an existing website or storefront. Keep the public domain and URLs stable wherever possible. Changing a platform does not require changing the links customers and search engines already use. Search rankings can still fluctuate.

## 1. Record what exists before building routes

- Save the old sitemap index and all child sitemaps. Crawl links from the homepage, menus, pagination and page content. Include products, collections, categories, guides, articles, translations, images, PDFs and existing redirects.
- Add landing pages from Search Console, analytics, referral links and access logs where available. Capture clicks, impressions, organic visits and orders by landing page and date. Mark high-traffic and high-revenue pages for manual checks.
- Keep a migration register in the private site project. Record the old URL, current response and canonical, page identity, intended outcome, expected destination, reason for any exception, and actual test result. Keep raw logs and private analytics outside Git.

## 2. Give each URL an explicit outcome

| Outcome | Expected behavior |
| --- | --- |
| Retained | The original canonical URL returns 200 with the same product, collection or content. Keep spelling, case, encoding, trailing slash and meaningful parameters. Route internally to the new implementation. |
| Moved or merged | When a change is unavoidable, send one HTTP 301 or 308 directly to the equivalent final 200 page. Update existing redirects too. Keep redirects for at least a year and preferably for as long as links are used. |
| Retired | Confirm there is no suitable replacement. Return 404 or 410 and remove internal links and sitemap entries. Never send unrelated pages to the homepage. |
| Private or transactional | Test cart, account and checkout flows separately. Exclude them from the public sitemap and keep appropriate indexing restrictions. |

Keep temporarily out-of-stock products available at their existing URLs with accurate availability. Check that variant links still select the correct option. A generic shop page with status 200 does not establish that a product survived.

## 3. Verify the release before switching domains

- Request every recorded path on the deployed preview. Record the first response, redirect chain, final status and canonical. Compare the rendered content with the expected page. Check real links in navigation and product lists, including pages reached without a click handler.
- Confirm page-specific titles, descriptions, headings, important copy, images and structured data. For products, verify identity, price, currency and availability. Check the initial HTML and the rendered page.
- Each distinct indexable page should declare its own absolute production canonical. Check language alternates, internal links and sitemap entries against the same final URLs. Exclude redirects, errors, duplicates and private pages from the sitemap.
- Keep previews out of search. Test the same build locally with the real hostname and production routing. Inspect `robots.txt`, HTML robots directives and `X-Robots-Tag` on HTML and assets. Check Worker responses and static files separately. A blanket block in `public/_headers` or `public/robots.txt` can survive a domain switch.
- Verify HTTPS, domain aliases, Search Console ownership, analytics and the sitemap endpoint. Preserve the old sitemap address or point it to the new one. Document who can roll back and how to restore traffic without losing new orders.

**Hold launch** for unexplained missing URLs, wrong destinations, unexpected indexing blocks, or important pages that fail content or canonical checks. Review exceptions with the site owner.

## 4. Verify production and monitor

Repeat the URL checks on the public domain immediately after launch. Inspect priority pages in Search Console, submit the production sitemap and verify tracking. Check crawl errors, indexing, Google-selected canonicals, clicks and organic orders daily during the first week and weekly until stable. Compare equivalent periods and investigate losses by page type. Keep the old system available for rollback until traffic has moved and checks pass.

See Google Search Central on [changing hosting](https://developers.google.com/search/docs/crawling-indexing/site-move-no-url-changes), [changing URLs](https://developers.google.com/search/docs/crawling-indexing/site-move-with-url-changes) and [canonical URLs](https://developers.google.com/search/docs/crawling-indexing/consolidate-duplicate-urls).
