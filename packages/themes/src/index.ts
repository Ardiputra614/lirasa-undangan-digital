// Layout tema ditemukan otomatis oleh scripts/build.mjs dari folder layouts/ dan ditulis ke layouts.gen.ts.
// Menambah layout baru = tambah layouts/NamaLayout.tsx (+ .module.css), lalu build. Selebihnya diatur dari registry di panel admin.
export { loadTheme, LAYOUTS } from './layouts.gen';
export type { ThemeProps } from './shared';
