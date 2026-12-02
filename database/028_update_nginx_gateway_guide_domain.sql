-- Perbarui teks panduan yang terpengaruh tanpa mengubah checksum migrasi 027.
WITH guide AS (
    SELECT page.page_id,
           replace(
               replace(
                   replace(
                       replace(page.content::text, '443. kevinside.com menuju', '443. yukiii-kevinside.com menuju'),
                       'https://kevinside.com', 'https://yukiii-kevinside.com'
                   ),
                   'make dev EDGE=1 atau make up EDGE=1', 'make dev atau make up'
               ),
               'make k8s-two-nodes EDGE=1', 'make k8s-two-nodes'
           )::jsonb AS content
    FROM public.pages AS page
    JOIN public."user" AS owner ON owner.user_id = page.user_id
    WHERE owner.username = 'admin'
      AND page.title = 'Panduan Nginx dan HTTPS KevInside untuk Dev, Docker, dan K3s'
      AND NOT page.is_deleted
)
UPDATE public.pages AS page
SET content = guide.content
FROM guide
WHERE page.page_id = guide.page_id
  AND page.content IS DISTINCT FROM guide.content;
