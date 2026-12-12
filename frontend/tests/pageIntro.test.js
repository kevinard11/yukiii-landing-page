import { createSSRApp, h } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { expect, test } from 'vitest'
import PageIntro from '../src/components/PageIntro.vue'

test('menampilkan judul dan memperlakukan deskripsi sebagai teks', async () => {
  const app = createSSRApp({
    render: () => h(PageIntro, {
      number: '01',
      eyebrow: 'Workspace',
      title: 'Daftar tugas',
      description: '<b>Deskripsi</b>',
    }),
  })
  const output = await renderToString(app)
  expect(output).toContain('<h1>Daftar tugas</h1>')
  expect(output).toContain('&lt;b&gt;Deskripsi&lt;/b&gt;')
})
