// PriceRadar UAE — Desktop Card Search, Price Tracker & Interactive Analytics Controller

const I18N = {
  ar: {
    app_title: 'رادار الأسعار',
    app_sub: 'بحث عام • بطاقات • تتبع وتحليل الأسعار',
    tab_search: 'البحث بالبطاقات',
    tab_tracked: 'التتبع والتحليل',
    tab_settings: 'الدول والإعدادات',
    btn_search: 'بحث شامل',
    try_label: 'جرّب:',
    btn_direct_url: '🔗 تتبع رابط مباشر',
    btn_demo: '✨ معاينة تجريبية',
    searching_msg: 'جاري البحث العام في المتاجر واستخراج وتحليل الأسعار...',
    kpi_lowest: '🏆 أفضل سعر (جديد)',
    kpi_avg: '📊 متوسط السوق',
    kpi_high: '📈 أعلى سعر',
    kpi_stores: '🏪 المتاجر والعروض',
    btn_track_product: '🔔 تتبّع هذا المنتج',
    btn_export: '📥 تصدير Excel',
    btn_force_live: '🔄 تحديث حي',
    sort_label: 'ترتيب:',
    sort_low: 'الأرخص أولاً',
    sort_high: 'الأغلى أولاً',
    sort_rating: 'الأعلى تقييماً',
    hide_refurb: '♻️ إخفاء المستعمل والمجدّد',
    hide_acc: 'إخفاء الإكسسوارات',
    refurb_badge: '♻️ مجدّد / مستعمل',
    cache_hit_lbl: '⚡ من الكاش (0 رصيد)',
    serper_stat_lbl: '⚡ استهلاك Serper هذا الشهر:',
    cache_stat_lbl: '💾 عمليات وفّرها الكاش الذكي:',
    btn_clear_cache: '🧹 مسح الكاش',
    cache_cleared_toast: 'تم مسح الكاش المحلي بنجاح 🧹',
    tg_title: '📲 تنبيهات انخفاض السعر على جوالك (Telegram مجاني)',
    tg_enable: 'تفعيل إرسال تنبيه فوري إلى تيليجرام عند نزول السعر',
    tg_hint: 'الطريقة في 30 ثانية: ابحث في تيليجرام عن @BotFather ← أرسل /newbot لنسخ الـ Token، ثم ابحث عن @userinfobot لنسخ رقم Chat ID (واضغط Start في البوت الجديد).',
    btn_tg_test: '📨 إرسال رسالة تجريبية على تيليجرام',
    welcome_title: 'ابحث عن أي منتج وقارن أسعاره في ثوانٍ',
    welcome_desc: 'يبحث رادار الأسعار تلقائياً في المتاجر المفتوحة عبر الويب (بدون التقيّد بمواقع محددة)، يعرض النتائج على شكل بطاقات مرتبة، يحلل متوسط السوق، ويتتبّع انخفاض الأسعار لك!',
    tracked_title: 'المنتجات المتتبَّعة وتحليل الأسعار',
    tracked_sub: 'يتم فحص الأسعار تلقائياً في الخلفية وإرسال تنبيه فوري على تيليجرام فور الوصول للسعر المستهدف',
    btn_refresh_all: '↻ تحديث كل الأسعار',
    no_tracked_title: 'لا توجد منتجات تحت التتبع حالياً',
    no_tracked_desc: 'ابحث عن أي منتج واضغط "تتبع السعر" أو الصق رابط منتج مباشر لبدء تسجيل تاريخ الأسعار وتحليلها.',
    countries_title: '🌍 الدول والعملات (الإمارات افتراضياً + قابل للتوسعة)',
    countries_desc: 'فعّل أي دولة إضافية لتظهر فوراً في قائمة البحث، أو أضف دولة مخصصة بالعملة وسعر الصرف.',
    add_custom_country: '➕ إضافة دولة مخصصة',
    btn_add_country: 'إضافة وتفعيل الدولة',
    engine_settings_title: '⚙️ إعدادات المحرك والكاش وتيليجرام',
    set_interval: 'فترة الفحص التلقائي في الخلفية',
    set_notify: 'تفعيل إشعارات ويندوز الفورية عند انخفاض السعر',
    set_serper: 'مفتاح Serper.dev (Google Shopping — 2,500 بحث مجاني)',
    set_serper_hint: 'يعمل البرنامج الآن بالمحرك المجاني المفتوح. وإذا أضفت مفتاح Serper.dev المجاني مستقبلاً (2,500 بحث مجاني) يفعل وضع Google Shopping الفوري.',
    btn_save_settings: '💾 حفظ جميع الإعدادات',
    modal_track_title: '🔔 إضافة إلى تتبّع الأسعار',
    lbl_prod_name: 'اسم المنتج',
    lbl_target_price: 'السعر المستهدف للتنبيه (اختياري)',
    btn_confirm_track: 'حفظ وبدء التتبع 🔔',
    modal_url_title: '🔗 فحص وتتبع رابط منتج مباشر',
    lbl_url: 'رابط صفحة المنتج من أي متجر',
    btn_check_url: 'فحص السعر الآن',
    cur_price: 'الحالي',
    low_price: 'الأدنى',
    avg_price: 'المتوسط',
    high_price: 'الأعلى',
    lbl_target_short: 'السعر المستهدف للتنبيه:',
    btn_update_target: 'تحديث الهدف',
    col_date: 'التاريخ',
    col_price: 'السعر',
    col_avg: 'المتوسط',
    col_store: 'المتجر',
    best_badge: '🏆 أفضل سعر',
    open_store: 'فتح المتجر ↗',
    track_card: 'تتبع 🔔',
    cheaper_by: 'أرخص بـ',
    pricier_by: 'أغلى بـ',
    sig_great: '🟢 فرصة شراء ممتازة',
    sig_fair: '🟡 سعر عادل',
    sig_high: '🔴 مرتفع حالياً',
    target_hit: '🎯 وصل للسعر المستهدف!',
    btn_chart: '📈 التحليل والمخطط',
    btn_refresh: '↻ تحديث',
    btn_del: '🗑️',
    saved_toast: 'تم الحفظ بنجاح ✓',
    tracked_added: 'تمت إضافة المنتج إلى قائمة التتبع 🔔',
    demo_loaded: 'تم تحميل بيانات معاينة للإمارات (AED) ✨',
    search_ph: 'ابحث عن أي منتج في جميع المتاجر... مثال: iPhone 16 Pro أو Sony WH-1000XM5',
  },
  en: {
    app_title: 'PriceRadar',
    app_sub: 'Broad Price Search • Cards • Tracking & Analytics',
    tab_search: 'Search Cards',
    tab_tracked: 'Tracking & Analytics',
    tab_settings: 'Countries & Settings',
    btn_search: 'Search All',
    try_label: 'Try:',
    btn_direct_url: '🔗 Track Direct URL',
    btn_demo: '✨ Load Demo',
    searching_msg: 'Searching open web stores, extracting & analyzing prices...',
    kpi_lowest: '🏆 Best Price (New)',
    kpi_avg: '📊 Market Avg',
    kpi_high: '📈 Highest Price',
    kpi_stores: '🏪 Stores Found',
    btn_track_product: '🔔 Track Product',
    btn_export: '📥 Export Excel',
    btn_force_live: '🔄 Live Refresh',
    sort_label: 'Sort:',
    sort_low: 'Lowest First',
    sort_high: 'Highest First',
    sort_rating: 'Top Rated',
    hide_refurb: '♻️ Hide Refurbished / Used',
    hide_acc: 'Hide Accessories',
    refurb_badge: '♻️ Refurbished / Used',
    cache_hit_lbl: '⚡ Cached (0 credits)',
    serper_stat_lbl: '⚡ Serper Usage This Month:',
    cache_stat_lbl: '💾 Searches Saved by Cache:',
    btn_clear_cache: '🧹 Clear Cache',
    cache_cleared_toast: 'Local search cache cleared 🧹',
    tg_title: '📲 Mobile Price-Drop Alerts (Free Telegram Bot)',
    tg_enable: 'Send instant Telegram alert when tracked price drops',
    tg_hint: '30-sec setup: Message @BotFather with /newbot to get Bot Token, then message @userinfobot for your Chat ID (and click Start on your new bot).',
    btn_tg_test: '📨 Send Test Telegram Message',
    welcome_title: 'Search Any Product & Compare Prices in Seconds',
    welcome_desc: 'PriceRadar discovers prices across open web stores automatically (not locked to specific sites), shows clean cards, analyzes market averages, and tracks drops!',
    tracked_title: 'Tracked Products & Price Analytics',
    tracked_sub: 'Auto-checks prices in the background and sends Telegram alerts when target price is reached',
    btn_refresh_all: '↻ Refresh All',
    no_tracked_title: 'No Tracked Products Yet',
    no_tracked_desc: 'Search any product and click Track, or paste a direct store link to start recording price history.',
    countries_title: '🌍 Countries & Currencies (UAE Default + Extensible)',
    countries_desc: 'Enable more countries anytime or add a custom country with its currency and exchange rate.',
    add_custom_country: '➕ Add Custom Country',
    btn_add_country: 'Add & Enable Country',
    engine_settings_title: '⚙️ Engine, Smart Cache & Telegram',
    set_interval: 'Background Auto-Check Interval',
    set_notify: 'Enable Windows Desktop Drop Notifications',
    set_serper: 'Serper.dev Key (Google Shopping — 2,500 Free)',
    set_serper_hint: 'App runs 100% free with open-web search. Adding a free Serper.dev key enables Google Shopping turbo mode.',
    btn_save_settings: '💾 Save All Settings',
    modal_track_title: '🔔 Add to Price Tracker',
    lbl_prod_name: 'Product Name',
    lbl_target_price: 'Alert Target Price (Optional)',
    btn_confirm_track: 'Save & Track 🔔',
    modal_url_title: '🔗 Inspect & Track Direct Product URL',
    lbl_url: 'Product page URL from any store',
    btn_check_url: 'Check Price Now',
    cur_price: 'Current',
    low_price: 'Lowest',
    avg_price: 'Average',
    high_price: 'Highest',
    lbl_target_short: 'Alert Target Price:',
    btn_update_target: 'Update Target',
    col_date: 'Date',
    col_price: 'Price',
    col_avg: 'Market Avg',
    col_store: 'Store',
    best_badge: '🏆 Best Price',
    open_store: 'Visit Store ↗',
    track_card: 'Track 🔔',
    cheaper_by: 'Below avg',
    pricier_by: 'Above avg',
    sig_great: '🟢 Great Deal',
    sig_fair: '🟡 Fair Price',
    sig_high: '🔴 High Price',
    target_hit: '🎯 Target Price Reached!',
    btn_chart: '📈 Analytics & Chart',
    btn_refresh: '↻ Refresh',
    btn_del: '🗑️',
    saved_toast: 'Saved ✓',
    tracked_added: 'Added to Price Tracker 🔔',
    demo_loaded: 'UAE (AED) Demo Preview Loaded ✨',
    search_ph: 'Search any product across all stores... e.g. iPhone 16 Pro',
  },
};

const state = {
  db: null,
  lastSearch: null,
  pendingTrack: null,
  activeChartId: null,
  activeCountry: 'AE',
};

function lang() {
  return state.db?.settings?.lang || 'ar';
}
function t(k) {
  return (I18N[lang()] || I18N.ar)[k] || k;
}

function fmtPrice(val, currency = 'AED') {
  if (!val || Number.isNaN(val)) return '—';
  return `${Number(val).toLocaleString(undefined, { maximumFractionDigits: 2 })} ${currency}`;
}

function showToast(msg) {
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.classList.remove('hidden');
  clearTimeout(window.__toastTimer);
  window.__toastTimer = setTimeout(() => el.classList.add('hidden'), 2600);
}

async function api(path, opts = {}) {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json' },
    ...opts,
  });
  return res.json();
}

function updateUsageUI() {
  const u = state.db?.serperUsage || {};
  const s = state.db?.settings || {};
  const monthCount = Number(u.monthCount || 0);
  const freeLimit = Number(u.freeLimit || 2500);
  const cacheHits = Number(u.cacheHits || 0);
  const cacheCount = Number(state.db?.cacheCount || 0);
  const hasKey = !!(s.serperApiKey || '').trim();

  const pill = document.getElementById('serper-pill');
  if (pill) {
    if (hasKey || monthCount > 0) {
      pill.textContent = `⚡ ${monthCount.toLocaleString()} / ${freeLimit.toLocaleString()}`;
    } else {
      pill.textContent = lang() === 'ar' ? '🌐 مجاني' : '🌐 Free';
    }
    pill.title =
      lang() === 'ar'
        ? `استهلاك Serper هذا الشهر: ${monthCount}/${freeLimit} • وفّر الكاش: ${cacheHits} بحث (${cacheCount} محفوظ)`
        : `Serper usage this month: ${monthCount}/${freeLimit} • Saved by cache: ${cacheHits} (${cacheCount} cached)`;
  }

  const statSerper = document.getElementById('set-serper-stat');
  if (statSerper) {
    statSerper.textContent = `${monthCount.toLocaleString()} / ${freeLimit.toLocaleString()}`;
  }
  const statCache = document.getElementById('set-cache-stat');
  if (statCache) {
    statCache.textContent =
      lang() === 'ar' ? `${cacheHits} (${cacheCount} محفوظ)` : `${cacheHits} (${cacheCount} cached)`;
  }
}

function applyThemeAndLang() {
  const l = lang();
  const th = state.db?.settings?.theme || 'dark';
  document.documentElement.lang = l;
  document.documentElement.dir = l === 'ar' ? 'rtl' : 'ltr';
  document.documentElement.setAttribute('data-theme', th);
  document.getElementById('btn-theme').textContent = th === 'dark' ? '☀️' : '🌙';
  document.getElementById('btn-lang').textContent = l === 'ar' ? 'EN' : 'عربي';
  document.getElementById('search-input').placeholder = t('search_ph');

  document.querySelectorAll('[data-i18n]').forEach((el) => {
    const key = el.getAttribute('data-i18n');
    if (key) el.textContent = t(key);
  });

  updateUsageUI();
  renderCountrySelect();
  renderCountriesSettings();
  renderRecentSearches();
  renderTracked();
  if (state.lastSearch) renderSearchResults(state.lastSearch);
}

function renderCountrySelect() {
  const sel = document.getElementById('country-select');
  const countries = (state.db?.settings?.countries || []).filter((c) => c.enabled);
  sel.innerHTML = '';
  for (const c of countries) {
    const opt = document.createElement('option');
    opt.value = c.code;
    opt.textContent = `${c.flag} ${lang() === 'ar' ? c.nameAr : c.nameEn} (${c.currency})`;
    sel.appendChild(opt);
  }
  if (countries.some((c) => c.code === state.activeCountry)) {
    sel.value = state.activeCountry;
  } else if (countries[0]) {
    state.activeCountry = countries[0].code;
    sel.value = state.activeCountry;
  }
}

function renderRecentSearches() {
  const row = document.getElementById('recent-row');
  const rec = state.db?.recent || [];
  if (rec.length === 0) {
    row.classList.add('hidden');
    return;
  }
  row.classList.remove('hidden');
  row.innerHTML = `<span class="chip-label">${lang() === 'ar' ? 'عمليات سابقة:' : 'Recent:'}</span>`;
  rec.slice(0, 6).forEach((r) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'quick-chip';
    b.textContent = `${r.query} (${fmtPrice(r.lowestPrice, r.currency)})`;
    b.onclick = () => runSearch(r.query, r.countryCode);
    row.appendChild(b);
  });
}

async function runSearch(query, countryCode = state.activeCountry, forceLive = false) {
  query = (query || '').trim();
  if (!query) return;
  document.getElementById('search-input').value = query;
  document.getElementById('empty-search').classList.add('hidden');
  document.getElementById('search-warning').classList.add('hidden');
  document.getElementById('analysis-section').classList.add('hidden');
  document.getElementById('cards-grid').innerHTML = '';
  document.getElementById('search-loading').classList.remove('hidden');

  try {
    const extra = forceLive ? '&nocache=1' : '';
    const data = await api(`/api/search?q=${encodeURIComponent(query)}&country=${encodeURIComponent(countryCode)}${extra}`);
    state.lastSearch = data;
    document.getElementById('search-loading').classList.add('hidden');
    renderSearchResults(data);
    await loadState(false);
    updateUsageUI();
    renderRecentSearches();
  } catch (e) {
    document.getElementById('search-loading').classList.add('hidden');
    const wb = document.getElementById('search-warning');
    wb.textContent = String(e);
    wb.classList.remove('hidden');
  }
}

function renderSearchResults(res) {
  const warn = document.getElementById('search-warning');
  const analysisSec = document.getElementById('analysis-section');
  const grid = document.getElementById('cards-grid');
  const empty = document.getElementById('empty-search');

  if (res.warning) {
    warn.textContent = res.warning;
    warn.classList.remove('hidden');
  } else {
    warn.classList.add('hidden');
  }

  if (!res.offers || res.offers.length === 0) {
    analysisSec.classList.add('hidden');
    grid.innerHTML = '';
    empty.classList.remove('hidden');
    return;
  }

  empty.classList.add('hidden');
  analysisSec.classList.remove('hidden');

  const an = res.analysis;
  const curr = res.country?.currency || 'AED';

  document.getElementById('kpi-lowest-val').textContent = fmtPrice(an.lowestPrice, curr);
  document.getElementById('kpi-lowest-sub').textContent = an.bestStore || '—';

  document.getElementById('kpi-avg-val').textContent = fmtPrice(an.averagePrice, curr);
  document.getElementById('kpi-avg-sub').textContent =
    lang() === 'ar' ? `الوسيط: ${fmtPrice(an.medianPrice, curr)}` : `Median: ${fmtPrice(an.medianPrice, curr)}`;

  document.getElementById('kpi-high-val').textContent = fmtPrice(an.highestPrice, curr);
  document.getElementById('kpi-high-sub').textContent =
    lang() === 'ar' ? `تفاوت الأسعار: ${an.spreadPct}%` : `Spread: ${an.spreadPct}%`;

  document.getElementById('kpi-stores-val').textContent = `${an.coreOfferCount}`;
  const subParts = [];
  if (an.refurbishedCount > 0) {
    subParts.push(lang() === 'ar' ? `+ ${an.refurbishedCount} مجدّد/مستعمل` : `+ ${an.refurbishedCount} refurb/used`);
  }
  if (an.accessoryCount > 0) {
    subParts.push(lang() === 'ar' ? `+ ${an.accessoryCount} إكسسوار` : `+ ${an.accessoryCount} accessories`);
  }
  document.getElementById('kpi-stores-sub').textContent =
    subParts.length > 0 ? subParts.join(' • ') : `${res.durationMs || 0} ms`;

  const vbar = document.getElementById('verdict-bar');
  vbar.className = `verdict-bar ${an.buySignal}`;
  document.getElementById('verdict-dot').textContent =
    an.buySignal === 'great' ? '🟢' : an.buySignal === 'fair' ? '🟡' : '🔴';
  document.getElementById('verdict-text').textContent =
    lang() === 'ar' ? an.signalReasonAr : an.signalReasonEn;

  const cacheBadge = document.getElementById('cache-badge');
  const forceBtn = document.getElementById('btn-force-live');
  if (res.fromCache) {
    const minsAgo = Math.floor((res.cacheAgeSec || 0) / 60);
    cacheBadge.textContent =
      minsAgo > 0 ? `${t('cache_hit_lbl')} • ${minsAgo}m` : t('cache_hit_lbl');
    cacheBadge.classList.remove('hidden');
    forceBtn.classList.remove('hidden');
  } else {
    cacheBadge.classList.add('hidden');
    forceBtn.classList.add('hidden');
  }

  renderFilteredCards();
}

function renderFilteredCards() {
  const res = state.lastSearch;
  if (!res || !res.offers) return;
  const grid = document.getElementById('cards-grid');
  grid.innerHTML = '';

  const hideRefurb = document.getElementById('chk-hide-refurb').checked;
  const hideAcc = document.getElementById('chk-hide-acc').checked;
  const minP = parseFloat(document.getElementById('filter-min').value) || 0;
  const maxP = parseFloat(document.getElementById('filter-max').value) || Infinity;
  const sortMode = document.getElementById('sort-select').value;

  let list = res.offers.filter((o) => {
    if (hideRefurb && o.isRefurbished) return false;
    if (hideAcc && o.isAccessory) return false;
    if (o.price < minP || o.price > maxP) return false;
    return true;
  });

  if (sortMode === 'price_asc') list.sort((a, b) => a.price - b.price);
  else if (sortMode === 'price_desc') list.sort((a, b) => b.price - a.price);
  else if (sortMode === 'rating') list.sort((a, b) => (b.rating || 0) - (a.rating || 0));

  for (const o of list) {
    const card = document.createElement('div');
    card.className = `price-card ${o.isBestPrice ? 'best-card' : ''} ${o.isRefurbished ? 'refurb-card' : ''} ${o.isAccessory ? 'acc-card' : ''}`;

    const diffVal = o.diffVsAvgPct || 0;
    const diffClass = diffVal <= -2 ? 'diff-good' : diffVal >= 4 ? 'diff-bad' : 'diff-neutral';
    const diffText =
      diffVal <= -1
        ? `${t('cheaper_by')} ${Math.abs(diffVal)}%`
        : diffVal >= 1
          ? `${t('pricier_by')} ${diffVal}%`
          : '≈ متوسط';

    const initials = (o.store || 'S').slice(0, 2).toUpperCase();
    const mediaHTML = o.image
      ? `<img src="${o.image}" alt="" onerror="this.outerHTML='<div class=store-monogram>${initials}</div>'" />`
      : `<div class="store-monogram">${initials}</div>`;

    const ribbonHTML = o.isRefurbished
      ? `<div class="refurb-ribbon">${t('refurb_badge')}</div>`
      : o.isBestPrice
        ? `<div class="best-ribbon">${t('best_badge')}</div>`
        : '';

    card.innerHTML = `
      ${ribbonHTML}
      <div class="card-media">${mediaHTML}</div>
      <div class="card-body">
        <div class="card-store-row">
          <span class="store-pill">${escapeHTML(o.store)}</span>
          ${o.rating > 0 ? `<span class="rating-pill">★ ${o.rating}</span>` : ''}
        </div>
        <div class="card-title" title="${escapeHTML(o.title)}">${escapeHTML(o.title)}</div>
        <div class="card-price-row">
          <div class="card-price">${fmtPrice(o.price, o.currency)}</div>
          <span class="diff-pill ${diffClass}">${diffText}</span>
        </div>
        <div class="card-actions">
          <button class="btn-outline btn-sm btn-card-track">${t('track_card')}</button>
          <a href="${o.url}" target="_blank" rel="noopener" class="btn-primary btn-sm">${t('open_store')}</a>
        </div>
      </div>
    `;

    card.querySelector('.btn-card-track').onclick = () => {
      openTrackModal({
        title: o.title,
        query: res.query,
        trackMode: 'search',
        countryCode: res.country?.code || state.activeCountry,
        currency: o.currency,
        image: o.image,
        bestStore: o.store,
        bestUrl: o.url,
        currentPrice: o.price,
        averagePrice: res.analysis?.averagePrice || o.price,
      });
    };

    grid.appendChild(card);
  }
}

// ==================== TRACKED PRODUCTS & SVG ANALYTICS ====================

function renderTracked() {
  const list = state.db?.tracked || [];
  document.getElementById('badge-tracked').textContent = list.length;
  const grid = document.getElementById('tracked-grid');
  const empty = document.getElementById('empty-tracked');
  grid.innerHTML = '';

  if (list.length === 0) {
    empty.classList.remove('hidden');
    return;
  }
  empty.classList.add('hidden');

  for (const item of list) {
    const card = document.createElement('div');
    card.className = `tracked-card ${item.alertTriggered ? 'alert-hit' : ''}`;
    const sigClass = item.buySignal === 'great' ? 'sig-great' : item.buySignal === 'fair' ? 'sig-fair' : 'sig-high';
    const sigText = item.alertTriggered ? t('target_hit') : t(`sig_${item.buySignal || 'fair'}`);
    const chg = item.changePct || 0;
    const chgHTML =
      chg < 0
        ? `<span class="diff-pill diff-good">📉 ${chg}%</span>`
        : chg > 0
          ? `<span class="diff-pill diff-bad">📈 +${chg}%</span>`
          : `<span class="diff-pill diff-neutral">0%</span>`;

    card.innerHTML = `
      <div class="tracked-top">
        <div>
          <div class="tracked-title">${escapeHTML(item.title)}</div>
          <div class="muted">${escapeHTML(item.bestStore || '')} • ${item.countryCode}</div>
        </div>
        <span class="signal-badge ${sigClass}">${sigText}</span>
      </div>

      <div class="tracked-prices">
        <div class="tracked-cur">${fmtPrice(item.currentPrice, item.currency)}</div>
        ${chgHTML}
      </div>

      <div class="tracked-metrics">
        <div><span>${t('low_price')}</span><strong class="txt-green">${fmtPrice(item.lowestPrice, item.currency)}</strong></div>
        <div><span>${t('avg_price')}</span><strong>${fmtPrice(item.averagePrice, item.currency)}</strong></div>
        <div><span>🎯 ${lang() === 'ar' ? 'الهدف' : 'Target'}</span><strong>${item.targetPrice > 0 ? fmtPrice(item.targetPrice, item.currency) : '—'}</strong></div>
      </div>

      <div class="sparkline-box">${buildSparklineSVG(item.history, item.targetPrice)}</div>

      <div class="tracked-actions">
        <button class="btn-primary btn-sm btn-open-chart">${t('btn_chart')}</button>
        <button class="btn-outline btn-sm btn-ref-one">${t('btn_refresh')}</button>
        ${item.bestUrl ? `<a href="${item.bestUrl}" target="_blank" rel="noopener" class="btn-outline btn-sm">${t('open_store')}</a>` : ''}
        <button class="btn-outline btn-sm btn-danger btn-del-one">${t('btn_del')}</button>
      </div>
    `;

    card.querySelector('.btn-open-chart').onclick = () => openChartModal(item);
    card.querySelector('.btn-ref-one').onclick = async (ev) => {
      const btn = ev.currentTarget;
      btn.disabled = true;
      btn.textContent = '⏳';
      const r = await api('/api/tracked/refresh', { method: 'POST', body: JSON.stringify({ id: item.id }) });
      await loadState(true);
      showToast(r.error ? r.error : t('saved_toast'));
    };
    card.querySelector('.btn-del-one').onclick = async () => {
      await api(`/api/tracked?id=${encodeURIComponent(item.id)}`, { method: 'DELETE' });
      await loadState(true);
    };

    grid.appendChild(card);
  }
}

function buildSparklineSVG(history, targetPrice) {
  if (!history || history.length < 2) {
    return `<svg viewBox="0 0 260 50" width="100%" height="50"><line x1="8" y1="25" x2="252" y2="25" stroke="#3b82f6" stroke-width="2" stroke-dasharray="4 4"/></svg>`;
  }
  const vals = history.map((h) => h.price);
  if (targetPrice > 0) vals.push(targetPrice);
  const min = Math.min(...vals) * 0.97;
  const max = Math.max(...vals) * 1.03;
  const span = Math.max(1, max - min);
  const W = 260, H = 50, pad = 6;
  const pts = history.map((h, i) => {
    const x = pad + (i / (history.length - 1)) * (W - pad * 2);
    const y = H - pad - ((h.price - min) / span) * (H - pad * 2);
    return `${x.toFixed(1)},${y.toFixed(1)}`;
  });
  let targetLine = '';
  if (targetPrice > 0) {
    const ty = H - pad - ((targetPrice - min) / span) * (H - pad * 2);
    targetLine = `<line x1="${pad}" y1="${ty.toFixed(1)}" x2="${W - pad}" y2="${ty.toFixed(1)}" stroke="#10b981" stroke-width="1.3" stroke-dasharray="4 3"/>`;
  }
  return `
    <svg viewBox="0 0 ${W} ${H}" width="100%" height="${H}">
      ${targetLine}
      <polyline fill="none" stroke="#3b82f6" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" points="${pts.join(' ')}" />
    </svg>
  `;
}

function openChartModal(item) {
  state.activeChartId = item.id;
  document.getElementById('chart-title').textContent = item.title;
  document.getElementById('chart-sub').textContent = `${item.bestStore || ''} • ${item.history.length} ${lang() === 'ar' ? 'قراءة مسجلة' : 'records'}`;
  document.getElementById('ch-cur').textContent = fmtPrice(item.currentPrice, item.currency);
  document.getElementById('ch-low').textContent = fmtPrice(item.lowestPrice, item.currency);
  document.getElementById('ch-avg').textContent = fmtPrice(item.averagePrice, item.currency);
  document.getElementById('ch-high').textContent = fmtPrice(item.highestPrice, item.currency);
  document.getElementById('ch-target-input').value = item.targetPrice || '';

  // Build Detailed Interactive SVG Area Chart
  const hist = item.history || [];
  const W = 680, H = 220, padL = 56, padR = 24, padT = 22, padB = 34;
  const prices = hist.map((h) => h.price);
  if (item.targetPrice > 0) prices.push(item.targetPrice);
  const min = Math.min(...prices) * 0.96;
  const max = Math.max(...prices) * 1.04;
  const span = Math.max(1, max - min);

  const coords = hist.map((h, i) => {
    const x = hist.length === 1 ? W / 2 : padL + (i / (hist.length - 1)) * (W - padL - padR);
    const y = H - padB - ((h.price - min) / span) * (H - padT - padB);
    return { x, y, ...h };
  });

  const linePts = coords.map((c) => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ');
  const areaPts = coords.length
    ? `${coords[0].x.toFixed(1)},${H - padB} ${linePts} ${coords[coords.length - 1].x.toFixed(1)},${H - padB}`
    : '';

  let targetSVG = '';
  if (item.targetPrice > 0) {
    const ty = H - padB - ((item.targetPrice - min) / span) * (H - padT - padB);
    targetSVG = `
      <line x1="${padL}" y1="${ty.toFixed(1)}" x2="${W - padR}" y2="${ty.toFixed(1)}" stroke="#10b981" stroke-width="1.8" stroke-dasharray="6 4"/>
      <text x="${padL + 6}" y="${(ty - 6).toFixed(1)}" direction="ltr" text-anchor="start" fill="#34d399" font-size="11" font-weight="700">Target: ${fmtPrice(item.targetPrice, item.currency)}</text>
    `;
  }

  const circles = coords
    .map(
      (c) => `
      <circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="4.5" fill="#f5b942" stroke="#0b1020" stroke-width="2">
        <title>${c.timestamp.slice(0, 10)}: ${fmtPrice(c.price, item.currency)} (${c.store})</title>
      </circle>
      <text x="${c.x.toFixed(1)}" y="${(c.y - 10).toFixed(1)}" text-anchor="middle" fill="#e2e8f0" font-size="10.5" font-weight="700">${Math.round(c.price)}</text>
      <text x="${c.x.toFixed(1)}" y="${H - 12}" text-anchor="middle" fill="#94a3b8" font-size="10">${c.timestamp.slice(5, 10)}</text>
    `
    )
    .join('');

  document.getElementById('svg-chart-wrap').innerHTML = `
    <svg viewBox="0 0 ${W} ${H}" width="100%" height="220">
      <defs>
        <linearGradient id="areaGrad" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#3b82f6" stop-opacity="0.38"/>
          <stop offset="100%" stop-color="#3b82f6" stop-opacity="0.0"/>
        </linearGradient>
      </defs>
      <line x1="${padL}" y1="${H - padB}" x2="${W - padR}" y2="${H - padB}" stroke="rgba(148,163,184,0.28)" />
      ${targetSVG}
      ${areaPts ? `<polygon points="${areaPts}" fill="url(#areaGrad)" />` : ''}
      ${linePts ? `<polyline fill="none" stroke="#3b82f6" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" points="${linePts}" />` : ''}
      ${circles}
    </svg>
  `;

  const tbody = document.getElementById('chart-history-body');
  tbody.innerHTML = [...hist]
    .reverse()
    .map(
      (h) => `
      <tr>
        <td>${h.timestamp.slice(0, 16).replace('T', ' ')}</td>
        <td><strong>${fmtPrice(h.price, item.currency)}</strong></td>
        <td>${fmtPrice(h.avgPrice, item.currency)}</td>
        <td>${escapeHTML(h.store)}</td>
      </tr>
    `
    )
    .join('');

  document.getElementById('modal-chart').classList.remove('hidden');
}

// ==================== COUNTRIES & SETTINGS ====================

function renderCountriesSettings() {
  const wrap = document.getElementById('countries-list');
  const countries = state.db?.settings?.countries || [];
  wrap.innerHTML = '';

  for (const c of countries) {
    const div = document.createElement('div');
    div.className = `country-item ${c.enabled ? 'enabled' : ''}`;
    div.innerHTML = `
      <div>
        <strong>${c.flag} ${lang() === 'ar' ? c.nameAr : c.nameEn}</strong>
        <div class="muted">${c.currency} (${c.currencySymbol})</div>
      </div>
      <input type="checkbox" ${c.enabled ? 'checked' : ''} ${c.code === 'AE' ? 'disabled' : ''} />
    `;
    const chk = div.querySelector('input');
    chk.onchange = async () => {
      c.enabled = chk.checked;
      await api('/api/countries', { method: 'POST', body: JSON.stringify(c) });
      await loadState(true);
      showToast(t('saved_toast'));
    };
    wrap.appendChild(div);
  }

  const s = state.db?.settings;
  if (s) {
    document.getElementById('set-interval').value = String(s.checkIntervalMinutes || 360);
    document.getElementById('set-cache-mins').value = String(s.cacheMinutes || 30);
    document.getElementById('set-serper').value = s.serperApiKey || '';
    document.getElementById('set-tg-enabled').checked = !!s.telegramEnabled;
    document.getElementById('set-tg-token').value = s.telegramBotToken || '';
    document.getElementById('set-tg-chat').value = s.telegramChatId || '';
  }
  updateUsageUI();
}

// ==================== MODALS & EVENTS ====================

function openTrackModal(payload) {
  state.pendingTrack = payload;
  document.getElementById('trk-title').value = payload.title || payload.query || '';
  const suggested = payload.currentPrice > 0 ? Math.round(payload.currentPrice * 0.92) : '';
  document.getElementById('trk-target').value = suggested;
  document.getElementById('trk-cur-hint').textContent =
    payload.currentPrice > 0
      ? `${lang() === 'ar' ? 'السعر الحالي:' : 'Current:'} ${fmtPrice(payload.currentPrice, payload.currency)}`
      : '';
  document.getElementById('modal-track').classList.remove('hidden');
}

function escapeHTML(str) {
  return String(str || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

async function loadState(rerender = true) {
  state.db = await api('/api/state');
  if (!state.activeCountry) {
    state.activeCountry = state.db.settings.defaultCountry || 'AE';
  }
  if (rerender) applyThemeAndLang();
}

function bindEvents() {
  // Tabs
  document.querySelectorAll('.nav-tab').forEach((btn) => {
    btn.onclick = () => {
      document.querySelectorAll('.nav-tab').forEach((b) => b.classList.remove('active'));
      document.querySelectorAll('.tab-panel').forEach((p) => p.classList.remove('active'));
      btn.classList.add('active');
      document.getElementById(`tab-${btn.dataset.tab}`).classList.add('active');
    };
  });

  // Search form & quick chips
  document.getElementById('search-form').onsubmit = (e) => {
    e.preventDefault();
    runSearch(document.getElementById('search-input').value);
  };
  document.querySelectorAll('.quick-chip').forEach((b) => {
    b.onclick = () => runSearch(b.dataset.q);
  });

  // Filter & Sort
  ['sort-select', 'filter-min', 'filter-max', 'chk-hide-refurb', 'chk-hide-acc'].forEach((id) => {
    document.getElementById(id).addEventListener('input', renderFilteredCards);
    document.getElementById(id).addEventListener('change', renderFilteredCards);
  });

  // Serper Pill click -> jump to Settings tab
  const serperPill = document.getElementById('serper-pill');
  if (serperPill) {
    serperPill.style.cursor = 'pointer';
    serperPill.onclick = () => {
      const settingsTab = document.querySelector('.nav-tab[data-tab="settings"]');
      if (settingsTab) settingsTab.click();
    };
  }

  // Force Live Search (bypass 30-min Smart Cache)
  document.getElementById('btn-force-live').onclick = () => {
    if (!state.lastSearch?.query) return;
    runSearch(state.lastSearch.query, state.lastSearch.country?.code || state.activeCountry, true);
  };

  // Clear Local Smart Cache
  document.getElementById('btn-clear-cache').onclick = async () => {
    await api('/api/cache/clear', { method: 'POST', body: '{}' });
    await loadState(true);
    showToast(t('cache_cleared_toast'));
  };

  // Test Telegram Bot Alert
  document.getElementById('btn-tg-test').onclick = async (e) => {
    const btn = e.currentTarget;
    btn.disabled = true;
    btn.textContent = '⏳...';
    try {
      const r = await api('/api/telegram/test', {
        method: 'POST',
        body: JSON.stringify({
          telegramBotToken: document.getElementById('set-tg-token').value.trim(),
          telegramChatId: document.getElementById('set-tg-chat').value.trim(),
        }),
      });
      showToast(r.message || (r.ok ? t('saved_toast') : 'Telegram Error'));
    } catch (err) {
      showToast(String(err));
    } finally {
      btn.disabled = false;
      btn.textContent = t('btn_tg_test');
    }
  };

  // Country Select
  document.getElementById('country-select').onchange = (e) => {
    state.activeCountry = e.target.value;
  };

  // Language & Theme
  document.getElementById('btn-lang').onclick = async () => {
    state.db.settings.lang = lang() === 'ar' ? 'en' : 'ar';
    await api('/api/settings', { method: 'POST', body: JSON.stringify(state.db.settings) });
    applyThemeAndLang();
  };
  document.getElementById('btn-theme').onclick = async () => {
    state.db.settings.theme = state.db.settings.theme === 'dark' ? 'light' : 'dark';
    await api('/api/settings', { method: 'POST', body: JSON.stringify(state.db.settings) });
    applyThemeAndLang();
  };

  // Track whole search query
  document.getElementById('btn-track-query').onclick = () => {
    if (!state.lastSearch) return;
    const r = state.lastSearch;
    openTrackModal({
      title: r.query,
      query: r.query,
      trackMode: 'search',
      countryCode: r.country?.code || state.activeCountry,
      currency: r.country?.currency || 'AED',
      bestStore: r.analysis?.bestStore || '',
      bestUrl: r.analysis?.bestUrl || '',
      currentPrice: r.analysis?.lowestPrice || 0,
      averagePrice: r.analysis?.averagePrice || 0,
    });
  };

  // Confirm Track Modal
  document.getElementById('track-form').onsubmit = async (e) => {
    e.preventDefault();
    if (!state.pendingTrack) return;
    const payload = {
      ...state.pendingTrack,
      title: document.getElementById('trk-title').value.trim(),
      targetPrice: parseFloat(document.getElementById('trk-target').value) || 0,
    };
    await api('/api/tracked', { method: 'POST', body: JSON.stringify(payload) });
    document.getElementById('modal-track').classList.add('hidden');
    await loadState(true);
    showToast(t('tracked_added'));
  };

  // Direct URL Modal
  const openUrlM = () => {
    document.getElementById('url-input').value = '';
    document.getElementById('url-result').classList.add('hidden');
    document.getElementById('modal-url').classList.remove('hidden');
  };
  document.getElementById('btn-open-url-modal').onclick = openUrlM;
  document.getElementById('btn-add-url-2').onclick = openUrlM;

  document.getElementById('url-form').onsubmit = async (e) => {
    e.preventDefault();
    const rawUrl = document.getElementById('url-input').value.trim();
    const btn = document.getElementById('btn-url-check');
    const prev = document.getElementById('url-result');
    btn.disabled = true;
    btn.textContent = '⏳...';
    const r = await api('/api/inspect-url', {
      method: 'POST',
      body: JSON.stringify({ url: rawUrl, country: state.activeCountry }),
    });
    btn.disabled = false;
    btn.textContent = t('btn_check_url');
    if (r.error) {
      prev.textContent = r.error;
      prev.classList.remove('hidden');
      return;
    }
    const o = r.offer;
    document.getElementById('modal-url').classList.add('hidden');
    openTrackModal({
      title: o.title,
      query: o.title,
      trackMode: 'url',
      directUrl: o.url,
      countryCode: state.activeCountry,
      currency: o.currency,
      image: o.image,
      bestStore: o.store,
      bestUrl: o.url,
      currentPrice: o.price,
      averagePrice: o.price,
    });
  };

  // Demo Preview button
  document.getElementById('btn-load-demo').onclick = async () => {
    const r = await api('/api/demo', { method: 'POST' });
    state.lastSearch = r.search;
    await loadState(true);
    renderSearchResults(r.search);
    showToast(t('demo_loaded'));
  };

  // Refresh All Tracked
  document.getElementById('btn-refresh-all').onclick = async (e) => {
    const btn = e.currentTarget;
    btn.disabled = true;
    btn.textContent = '⏳...';
    await api('/api/tracked/refresh', { method: 'POST', body: '{}' });
    btn.disabled = false;
    btn.textContent = t('btn_refresh_all');
    await loadState(true);
    showToast(t('saved_toast'));
  };

  // Save Target inside Chart Modal
  document.getElementById('btn-save-target').onclick = async () => {
    if (!state.activeChartId) return;
    const tp = parseFloat(document.getElementById('ch-target-input').value) || 0;
    const updated = await api('/api/tracked', {
      method: 'PATCH',
      body: JSON.stringify({ id: state.activeChartId, targetPrice: tp }),
    });
    await loadState(true);
    openChartModal(updated);
    showToast(t('saved_toast'));
  };

  // Save Settings Form
  document.getElementById('settings-form').onsubmit = async (e) => {
    e.preventDefault();
    const s = { ...state.db.settings };
    s.checkIntervalMinutes = parseInt(document.getElementById('set-interval').value, 10) || 360;
    s.cacheMinutes = parseInt(document.getElementById('set-cache-mins').value, 10) || 30;
    s.serperApiKey = document.getElementById('set-serper').value.trim();
    s.telegramEnabled = document.getElementById('set-tg-enabled').checked;
    s.telegramBotToken = document.getElementById('set-tg-token').value.trim();
    s.telegramChatId = document.getElementById('set-tg-chat').value.trim();
    await api('/api/settings', { method: 'POST', body: JSON.stringify(s) });
    await loadState(true);
    showToast(t('saved_toast'));
  };

  // Add Custom Country Form
  document.getElementById('add-country-form').onsubmit = async (e) => {
    e.preventDefault();
    const payload = {
      code: document.getElementById('cc-code').value.trim().toUpperCase(),
      flag: document.getElementById('cc-flag').value.trim() || '🌍',
      nameAr: document.getElementById('cc-ar').value.trim(),
      nameEn: document.getElementById('cc-en').value.trim(),
      currency: document.getElementById('cc-curr').value.trim().toUpperCase(),
      currencySymbol: document.getElementById('cc-sym').value.trim(),
      usdToLocal: parseFloat(document.getElementById('cc-rate').value) || 1,
      enabled: true,
      querySuffixEn: `price ${document.getElementById('cc-en').value.trim()} ${document.getElementById('cc-curr').value.trim().toUpperCase()}`,
    };
    await api('/api/countries', { method: 'POST', body: JSON.stringify(payload) });
    e.target.reset();
    await loadState(true);
    showToast(t('saved_toast'));
  };

  // Close Modals
  document.querySelectorAll('.close-btn').forEach((btn) => {
    btn.onclick = () => document.getElementById(btn.dataset.close).classList.add('hidden');
  });
}

bindEvents();
loadState(true);
