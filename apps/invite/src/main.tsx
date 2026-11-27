// Runtime halaman undangan: baca JSON yang di-inline Go, lalu muat chunk tema yang sesuai.
import { createRoot } from 'react-dom/client';
import { createElement } from 'react';
import type { PageData } from '@niskala/schema';

const el = document.getElementById('root')!;
const data = JSON.parse(document.getElementById('tg-data')!.textContent || '{}') as PageData;
const src = el.dataset.js!;

import(/* @vite-ignore */ src).then((m) => {
  createRoot(el).render(createElement(m.default, { data }));
});
