# Ön Yüz Mimarisi (Frontend Architecture)

KeywordHunter'ın arayüzü **derleme adımı olmayan**, tamamen yerel (CDN'siz) ve
**sıkı CSP** (`script-src 'self'; style-src 'self'` — hiçbir yerde `'unsafe-inline'` yok)
altında çalışan sunucu-taraflı bir uygulamadır.
Bu belge yeni bir ekran eklerken ya da mevcut bir ekranı değiştirirken uyulması
gereken sözleşmeyi tanımlar.

## İlkeler

1. **Satır içi betik yok.** Şablonlarda `<script>…</script>` gövdesi, `onclick=`
   vb. olay öznitelikleri ve `javascript:` URL'leri yasaktır.
   `pkg/web/templates_csp_test.go` bunu her şablon ve her JS dosyası için zorlar.
2. **Satır içi stil yok.** CSP `style-src 'self'`tir; tarayıcı şunları **engeller**:
   şablonlarda `<style>` bloğu ve `style="…"` özniteliği, JS'nin `innerHTML` /
   `KH.html` / `KH.render` ile eklediği HTML'deki `style="…"`, `el.setAttribute('style', …)`,
   D3 `.attr('style', …)` ve `document.createElement('style')`. Bunlar yerine:
   - Sabit görünüm → `kh.css` bileşen/yardımcı sınıfı ya da `static/css/pages/<sayfa>.css`
     (ör. başlangıçta boş çubuk için `.w-0`; ikon sprite'ı için `.kh-sprite`).
   - Çalışma anında hesaplanan değer → öğeyi ekledikten **sonra** CSSOM ile atayın:
     `el.style.width = pct + '%'`, `el.style.setProperty('--p', v)`,
     `el.style.animationDelay = i * 35 + 'ms'`, D3'te `.style('opacity', 0)`.
     CSP CSSOM'u engellemez. Değeri HTML'de taşımak gerekiyorsa `data-*` kullanın
     (`<div data-bar="42">` → `KH.enhance` genişliği verir; `data-from`/`data-to`).
   `templates_csp_test.go` şablonları, JS dosyalarını (vendor hariç) ve tüm sayfaların
   sunucu çıktısını tarar; politikada `'unsafe-*'` geçerse test kırılır. Vendor
   kütüphaneleri (Chart.js, datalabels, D3) yalnız CSSOM kullanır — yeni bir kütüphane
   eklerken tarayıcıda `securitypolicyviolation` olayı olmadığını doğrulayın.
3. **Sunucu ilk baytta doğruyu basar.** Dil (`{{t .Lang "anahtar"}}`), tema
   (`<html data-theme>`), rol (menü süzme, `data-write`) sunucuda çözülür;
   sayfa açılışında yanıp sönme ya da yetki sızıntısı olmaz.
4. **Dark web'den gelen her metin güvenilmezdir.** Şablonda `{{.Değer}}`
   (html/template otomatik kaçışlar), JS'de `KH.esc()`/`textContent`/`KH.html`
   kullanılır. Değerleri JS'ye ileti olarak taşımak için `data-*` öznitelikleri
   kullanılır — asla bir JS ifadesinin içine dize olarak gömülmez.
5. **Tek tasarım sistemi.** Tüm bileşenler `static/css/kh.css` içindedir
   (token → base → shell → components → motion → utilities). Sayfaya özgü
   küçük eklemeler `static/css/pages/<sayfa>.css` içinde durur. Renkler daima
   token'dır (`var(--primary)`, `var(--sev-3)`…); sabit hex kullanılmaz ki açık
   ve koyu tema birlikte çalışsın.
6. **Erişilebilirlik.** Her etkileşimli öğe gerçek bir `<button>`/`<a>`'dır;
   ikon-tek butonlarda `aria-label`, modallarda odak tuzağı (çekirdek sağlar),
   `prefers-reduced-motion` desteği (çekirdek sağlar). Görünen metni olan bir
   denetime `aria-label` verilecekse görünen metni içermelidir (WCAG 2.5.3);
   ikon-tek bağlantılar da ad taşır. Metin renkleri her temada en az 4.5:1
   kontrast sağlar (`--text-3` dahil). `e2e/tests/a11y.spec.js` her sayfayı
   axe-core ile tarar (koyu + açık tema); `serious`/`critical` ihlal CI'ı kırar.

## Sayfa iskeleti

```gotemplate
{{template "doc" .}}
<title>{{t .Lang "x.title"}} · KeywordHunter</title>
<link rel="stylesheet" href="/static/css/pages/x.css?v={{version}}">   {{/* isteğe bağlı */}}
{{template "body" .}}
{{template "shell" .}}
<main id="main" class="kh-page">            {{/* .narrow (1080px) | .full (kenarsız) */}}
  <header class="kh-header">
    <div>
      <div class="kh-eyebrow">…</div>      {{/* isteğe bağlı */}}
      <h1 class="kh-title">…</h1>
      <p class="kh-subtitle">…</p>
    </div>
    <div class="kh-actions">…</div>
  </header>
  …
</main>
{{template "shell_end" .}}
<script type="application/json" id="page-data">{{.pageData}}</script>  {{/* isteğe bağlı */}}
<script src="/static/js/pages/x.js?v={{version}}" defer></script>
</body>
</html>
```

Giriş ve ikinci doğrulama adımı aynı tek sütunlu form düzenini kullanır.
Tema ve dil düğmeleri `partials/auth.html` içindeki `auth_tools` şablonunda,
form stilleri `static/css/pages/login.css` dosyasındadır.

Paneldeki vaka sayıları `CaseCounts` ile okunur. `none` yalnızca bir filtre
değeridir. Devir özeti sunucuda zaman ve sayılardan oluşturulur. Ham kayıtları
ve analist notlarını bu metne eklemeyin. Her iki dildeki çıktıyı
`go test ./pkg/web -run TestCaseHandoff` ile kontrol edebilirsiniz.

Şablon yardımcıları: `t`, `pct` (dil duyarlı yüzde), `tags`, `truncate`, `formatTime`,
`isoTime`, `initials`, `icon`. Hata sayfaları için `s.renderError(c, 404|403)`.

Handler'lar `c.HTML` yerine **`s.render(c, status, "x.html", gin.H{...})`**
çağırır; bu `Lang`, `Theme`, `User`, `Role`, `IsAdmin`, `CanWrite`, `CSRF`,
`Nav`, `Crumb`, `I18n` alanlarını ekler. Menü yapısı `pkg/web/render.go`
içindeki `navLayout`'tadır.

## Davranış bağlama (event delegation)

```html
<button class="kh-btn sm danger" data-action="delete-item" data-id="{{.ID}}" data-name="{{.Name}}">Sil</button>
<select data-change="set-role" data-id="{{.ID}}">…</select>
<input data-input="filter-list"> <input data-enter="quick-search">
<form data-submit="create-user">…</form>
```

```js
(function () {
  'use strict';
  KH.act({
    'delete-item': async (el) => {
      if (!await KH.confirm({ title: KH.tr('Sil', 'Delete'), message: el.dataset.name, danger: true })) return;
      await KH.api('/api/items/' + encodeURIComponent(el.dataset.id) + '/delete', { method: 'POST', body: {} });
    },
  });
  document.addEventListener('DOMContentLoaded', () => { /* ilk yükleme */ });
})();
```

Yerleşik eylemler: `modal-open` (`data-target`), `modal-close`, `copy`
(`data-copy`, `data-copy-label`), `toggle-switch`, `theme-cycle`, `theme-set`,
`lang-toggle`, `palette`, `shortcuts`, `reload`, `menu-toggle` (`data-target`),
`pw-eye` (`data-target` = parola input id; göster/gizle).

## Çekirdek API (`static/js/app.js`)

`app.js` `defer` ile yüklenir. Sayfa gösterilmeden önce çalışması gereken tek
şey `static/js/boot.js`'tedir (`<head>`'de senkron): kesilen sayfalar arası
görünüm geçişinin Chromium'da ürettiği yakalanmamış `InvalidStateError`'ı
sessize alır. Küçük ve bağımlılıksız kalmalıdır; ilk boyama onu bekler.

| Yardımcı | Açıklama |
|---|---|
| `KH.api(url, {method, body})` | JSON + CSRF + `Accept-Language` (sayfa dili); 401 → giriş, hata → `Error(message)` — `message` sunucunun çevrilmiş iletisi, `err.code` kararlı hata kodu (`apierr.*`; davranışı metne değil koda bağlayın), `err.status`, `err.data` |
| `KH.toast(msg, 'ok'\|'err'\|'warn'\|'info')` | Bildirim |
| `KH.confirm({title, message, danger})` | `Promise<boolean>` |
| `KH.prompt({title, label, value, type, multiline})` | `window.prompt` yerine; `Promise<string\|null>` |
| `KH.openModal(id, {returnFocus})` / `KH.closeModal(id, {returnFocus})` | Odak tuzaklı modal; `returnFocus` kapanınca odağın döneceği öğe ya da onu kapanışta döndüren işlev (varsayılan: açılıştaki odak). Akış sonunda açılış düğmesi gizleniyorsa görünür bir hedef verin (ör. `closeModal(id, {returnFocus: $('x')})`); odak asla `<body>`'ye düşmemeli. Overlay'de `data-static` varsa arka plan tıklaması ve Esc kapatmaz (yalnız açık bir `modal-close` düğmesi; ör. bir kez gösterilen gizli değerler) |
| `KH.esc`, `KH.html\`…\``, `KH.raw`, `KH.render(el, html)` | Güvenli HTML |
| `KH.icon(name, cls)` | Sprite ikonu |
| `KH.sev(n)`, `KH.tags(str)`, `KH.fmtTime`, `KH.ago`, `KH.num`, `KH.short`, `KH.pctText(n)` | Biçimleme (dil duyarlı) |
| `KH.busy(btn, on, text)` | Buton meşgul durumu |
| `KH.data(id)` | `<script type="application/json">` sayfa verisi |
| `KH.t(key)`, `KH.tr(tr, en)`, `KH.lang` | i18n |
| `KH.palette()` + `kh:theme` olayı | Grafikler için tema renkleri |
| `KH.countUp(el)`, `KH.enhance(scope)` | `data-countup`, `data-ring`, `data-bar`, `.kh-reveal` |
| `KH.pwStrength(v)`, `KH.pwMeter(meter, label, v)` | Parola gücü (0–4) + `.pw-meter` / `.kh-pw` alanını boyar |

## Bileşenler (kh.css)

`kh-card` (`.accent`, `.flush`, `.tight`) · `kh-card-title`/`kh-card-head` ·
`kh-stat` (`.blue .purple .green .red .amber .cyan .orange`) ·
`kh-btn` (`.primary .ghost .subtle .danger .success .warn` × `.lg .sm .xs .icon .block`) ·
`kh-segment` · `kh-badge` (`.sev-1…5 .neutral .ok .err .warn .info .violet .mono`) ·
`kh-chip` · `kh-tag` · `kh-dot` (`.up .down .warn .unknown .pulse`) ·
`kh-field/kh-label/kh-input/kh-select/kh-textarea/kh-hint/kh-check/kh-switch` ·
`kh-form-grid` · `kh-table` (+`.num .center .right .muted .title .meta .link`) ·
`kh-rowactions` · `kh-empty` · `kh-skel` · `kh-progress` (`.thin .active`; dolgu `<div data-bar="n">`
ya da `.w-0` ile boş başlar, genişlik CSSOM ile) ·
`kh-meter` · `kh-menu` (`.at-cursor`) · `kh-alert` (`.ok .warn .err .info`) · `kh-modal-overlay > kh-modal`
(`.sm .lg`) · `kh-ring` · `kh-feed` · `kh-log` · `kh-engine-chip` · `kh-kbd` ·
`[data-tip]` ipucu · yardımcılar (`mt-*`, `mb-*`, `gap-*`, `flex`, `items-center`,
`justify-between`, `text-xs`, `w-0`, `c-ok`, `c-sev-3`, `kh-sprite`, …).

## Tema

`<html data-theme="auto|light|dark">`. `auto` sistem tercihini izler. Tercih
`theme` çerezinde saklanır ve sunucu tarafından basılır. Grafik çizen sayfalar
renkleri `KH.palette()`'ten alır ve `window.addEventListener('kh:theme', …)`
ile yeniden çizer.
