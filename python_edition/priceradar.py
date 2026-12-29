#!/usr/bin/env python3
"""
رادار الأسعار للويندوز — PriceRadar UAE v2.0 (Python Zero-Dependency Edition)
100% Free Multi-Engine Broad Open-Web UAE Price Discovery + Refurbished Guard + Smart Cache + Telegram Alerts.
Works smoothly under Windows 11 Smart App Control using official Microsoft Store Python.
"""

import argparse
import base64
import concurrent.futures
import csv
import gzip
import html
import io
import json
import os
import re
import ssl
import subprocess
import sys
import threading
import time
import urllib.parse
import urllib.request
import webbrowser
import xml.etree.ElementTree as ET
import zlib
from datetime import datetime, timezone
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

BASE_DIR = Path(__file__).resolve().parent
WEB_DIR = BASE_DIR / "web"
DATA_FILE = BASE_DIR / "priceradar_data.json"

BLOCKED_DOMAINS = [
    "youtube.com", "youtu.be", "wikipedia.org", "facebook.com", "instagram.com",
    "tiktok.com", "twitter.com", "x.com", "reddit.com", "pinterest.com",
    "linkedin.com", "quora.com", "gsmarena.com", "91mobiles.com", "kimovil.com",
    "versus.com", "nanoreview.net", "notebookcheck.net", "techradar.com",
    "tomsguide.com", "theverge.com", "cnet.com", "pcmag.com", "forbes.com",
    "bing.com", "google.com", "duckduckgo.com", "yahoo.com", "microsoft.com",
    "apple.com", "support.apple.com", "zhihu.com", "medium.com",
]

ACCESSORY_WORDS = [
    "case", "cover", "screen protector", "tempered glass", "charger", "cable",
    "adapter", "strap", "band", "pouch", "sleeve", "sticker", "skin", "stand",
    "holder", "mount", "silicone", "bumper", "glass film", "lens protector",
    "كفر", "غطاء", "حافظة", "واقي شاشة", "شاحن", "كيبل", "سلك", "حامل", "سوار", "ستيكر",
]

REFURBISHED_WORDS = [
    "refurbished", "refurb", "renewed", "pre-owned", "preowned", "pre owned",
    "used", "second hand", "second-hand", "open box", "open-box", "reconditioned",
    "grade a", "grade b", "grade c", "cpo", "like new", "demo unit", "ex-display",
    "مجدد", "مجددة", "مجدّد", "مجدّدة", "مستعمل", "مستعملة", "معاد تجديده", "مفتوح العلبة",
]

REFURBISHED_DOMAINS = [
    "cartlow.com", "revibe.me", "backmarket.com", "northladder.com",
    "refurbished.ae", "dubizzle.com", "swappa.com", "gazelle.com",
]

KNOWN_STORES = {
    "amazon.ae": "Amazon.ae",
    "noon.com": "Noon UAE",
    "sharafdg.com": "Sharaf DG",
    "uae.sharafdg.com": "Sharaf DG",
    "jumbo.ae": "Jumbo Electronics",
    "uae.microless.com": "Microless UAE",
    "microless.com": "Microless",
    "carrefouruae.com": "Carrefour UAE",
    "virginmegastore.ae": "Virgin Megastore",
    "emaxme.com": "Emax UAE",
    "luluhypermarket.com": "LuLu Hypermarket",
    "geekay.com": "Geekay Games",
    "gear-up.me": "Gear-Up.me",
    "aliexpress.com": "AliExpress",
    "ubuy.ae": "Ubuy UAE",
    "desertcart.ae": "Desertcart UAE",
    "extra.com": "eXtra",
    "jarir.com": "Jarir Bookstore",
    "istyle.ae": "iSTYLE UAE",
    "eros.ae": "Eros UAE",
    "mygsm.me": "MyGSM Dubai",
    "du.ae": "du UAE",
    "etisalat.ae": "e& UAE",
    "ae.pricena.com": "Pricena UAE",
    "pricena.com": "Pricena UAE",
    "kanbkam.com": "Kanbkam UAE",
    "cartlow.com": "Cartlow UAE",
    "revibe.me": "Revibe UAE",
    "computerplaza-online.com": "Computer Plaza Dubai",
    "gccgamers.com": "GCC Gamers",
}

RE_JSONLD = re.compile(r'(?is)<script[^>]+type=["\']application/ld\+json["\'][^>]*>(.*?)</script>')
RE_TITLE = re.compile(r'(?is)<title[^>]*>(.*?)</title>')
RE_META = re.compile(r'(?is)<meta\s+[^>]*>')
RE_ATTR = re.compile(r'(?i)([a-zA-Z0-9:_-]+)\s*=\s*(?:"([^"]*)"|\'([^\']*)\')')
RE_MICRO_PRICE = re.compile(r'(?i)itemprop=["\']price["\'][^>]*content=["\']([0-9][0-9,\.]*)["\']')
RE_MICRO_CURR = re.compile(r'(?i)itemprop=["\']priceCurrency["\'][^>]*content=["\']([A-Z]{3})["\']')
RE_JSON_EMBED_PRICE = re.compile(r'(?i)"(?:sale_price|final_price|price_amount|offerPrice|sellingPrice|currentPrice|lowPrice|price)"\s*:\s*"?([0-9]{2,6}(?:\.[0-9]{1,2})?)"?')
RE_NUMBER = re.compile(r'[0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?|[0-9]+(?:\.[0-9]{1,2})?')
RE_TAGS = re.compile(r'(?s)<[^>]+>')
RE_SPACE = re.compile(r'\s+')
RE_BING_ALGO = re.compile(r'(?is)<li[^>]+class="[^"]*b_algo[^"]*"[^>]*>(.*?)</li>')
RE_HREF_TITLE = re.compile(r'(?is)<h2[^>]*>\s*<a[^>]+href="([^"]+)"[^>]*>(.*?)</a>')
RE_DDG_LITE = re.compile(r'(?is)<a[^>]+class=[\'"]result-link[\'"][^>]+href=[\'"]([^\'"]+)[\'"][^>]*>(.*?)</a>.*?<td[^>]+class=[\'"]result-snippet[\'"][^>]*>(.*?)</td>')
RE_DDG_HTML = re.compile(r'(?is)<a[^>]+class="[^"]*result__a[^"]*"[^>]+href="([^"]+)"[^>]*>(.*?)</a>.*?<a[^>]+class="[^"]*result__snippet[^"]*"[^>]*>(.*?)</a>')
RE_YAHOO = re.compile(r'(?is)<h3[^>]+class="[^"]*title[^"]*"[^>]*>.*?<a[^>]+href="(https?://[^"]+)"[^>]*>(.*?)</a>.*?</h3>(.*?)</(?:div|li)>')

SSL_CTX = ssl.create_default_context()


def default_countries():
    return [
        {"code": "AE", "nameAr": "الإمارات", "nameEn": "United Arab Emirates", "flag": "🇦🇪", "currency": "AED", "currencySymbol": "د.إ", "usdToLocal": 3.6725, "enabled": True, "querySuffixEn": "price UAE AED", "querySuffixAr": "سعر الامارات درهم", "marketLocale": "en-AE", "currencyTokens": ["AED", "DHS", "Dhs.", "Dhs", "DH", "د.إ", "درهم"]},
        {"code": "SA", "nameAr": "السعودية", "nameEn": "Saudi Arabia", "flag": "🇸🇦", "currency": "SAR", "currencySymbol": "ر.س", "usdToLocal": 3.75, "enabled": False, "querySuffixEn": "price Saudi Arabia SAR", "querySuffixAr": "سعر السعودية ريال", "marketLocale": "en-SA", "currencyTokens": ["SAR", "SR", "ر.س", "ريال"]},
        {"code": "KW", "nameAr": "الكويت", "nameEn": "Kuwait", "flag": "🇰🇼", "currency": "KWD", "currencySymbol": "د.ك", "usdToLocal": 0.307, "enabled": False, "querySuffixEn": "price Kuwait KWD", "querySuffixAr": "سعر الكويت دينار", "marketLocale": "en-KW", "currencyTokens": ["KWD", "KD", "د.ك"]},
        {"code": "QA", "nameAr": "قطر", "nameEn": "Qatar", "flag": "🇶🇦", "currency": "QAR", "currencySymbol": "ر.ق", "usdToLocal": 3.64, "enabled": False, "querySuffixEn": "price Qatar QAR", "querySuffixAr": "سعر قطر ريال", "marketLocale": "en-QA", "currencyTokens": ["QAR", "QR", "ر.ق"]},
        {"code": "BH", "nameAr": "البحرين", "nameEn": "Bahrain", "flag": "🇧🇭", "currency": "BHD", "currencySymbol": "د.ب", "usdToLocal": 0.376, "enabled": False, "querySuffixEn": "price Bahrain BHD", "querySuffixAr": "سعر البحرين دينار", "marketLocale": "en-BH", "currencyTokens": ["BHD", "BD", "د.ب"]},
        {"code": "OM", "nameAr": "عُمان", "nameEn": "Oman", "flag": "🇴🇲", "currency": "OMR", "currencySymbol": "ر.ع", "usdToLocal": 0.385, "enabled": False, "querySuffixEn": "price Oman OMR", "querySuffixAr": "سعر عمان ريال", "marketLocale": "en-OM", "currencyTokens": ["OMR", "RO", "ر.ع"]},
        {"code": "EG", "nameAr": "مصر", "nameEn": "Egypt", "flag": "🇪🇬", "currency": "EGP", "currencySymbol": "ج.م", "usdToLocal": 49.5, "enabled": False, "querySuffixEn": "price Egypt EGP", "querySuffixAr": "سعر مصر جنيه", "marketLocale": "en-EG", "currencyTokens": ["EGP", "LE", "ج.م", "جنيه"]},
        {"code": "US", "nameAr": "أمريكا (عالمي)", "nameEn": "United States (Global)", "flag": "🇺🇸", "currency": "USD", "currencySymbol": "$", "usdToLocal": 1.0, "enabled": False, "querySuffixEn": "price buy USD", "querySuffixAr": "price buy USD", "marketLocale": "en-US", "currencyTokens": ["USD", "$"]},
    ]


def now_iso():
    return datetime.now(timezone.utc).astimezone().isoformat(timespec="seconds")


def clean_text(s):
    s = RE_TAGS.sub(" ", s or "")
    s = html.unescape(s)
    return RE_SPACE.sub(" ", s).strip()


def unwrap_redirect_url(raw_url):
    """Unwrap Bing ck/a base64 redirects, DuckDuckGo uddg redirects, and Yahoo /RU= redirects."""
    if not raw_url:
        return ""
    raw_url = html.unescape(raw_url.strip())
    if raw_url.startswith("//"):
        raw_url = "https:" + raw_url

    # 1. Bing ck/a?u=a1<base64url>
    if "bing.com/ck/a" in raw_url:
        try:
            qs = urllib.parse.parse_qs(urllib.parse.urlparse(raw_url).query)
            u_param = (qs.get("u") or [""])[0]
            if u_param.startswith("a1"):
                b64 = u_param[2:]
                pad = "=" * ((4 - len(b64) % 4) % 4)
                decoded = base64.urlsafe_b64decode(b64 + pad).decode("utf-8", errors="ignore")
                if decoded.startswith("http"):
                    return decoded.split("#")[0]
        except Exception:
            pass

    # 2. DuckDuckGo uddg=
    if "uddg=" in raw_url:
        try:
            qs = urllib.parse.parse_qs(urllib.parse.urlparse(raw_url).query)
            if qs.get("uddg"):
                return qs["uddg"][0].split("#")[0]
        except Exception:
            pass

    # 3. Yahoo /RU=
    if "/RU=" in raw_url:
        try:
            part = raw_url.split("/RU=", 1)[1].split("/RK=", 1)[0]
            dec = urllib.parse.unquote(part)
            if dec.startswith("http"):
                return dec.split("#")[0]
        except Exception:
            pass

    return raw_url.split("#")[0]


def extract_domain(raw_url):
    try:
        h = (urllib.parse.urlparse(raw_url).hostname or "").lower()
        for prefix in ("www.", "m."):
            if h.startswith(prefix):
                h = h[len(prefix):]
        return h
    except Exception:
        return ""


def is_blocked(dom):
    return any(dom == b or dom.endswith("." + b) for b in BLOCKED_DOMAINS)


def friendly_store(dom):
    if dom in KNOWN_STORES:
        return KNOWN_STORES[dom]
    part = dom.split(".")[0] if dom else "Store"
    return part[:1].upper() + part[1:]


def parse_number(s):
    m = RE_NUMBER.search(str(s or ""))
    if not m:
        return 0.0
    try:
        return float(m.group(0).replace(",", ""))
    except Exception:
        return 0.0


def parse_float_any(v):
    if isinstance(v, (int, float)):
        return float(v)
    return parse_number(v)


def contains_arabic(s):
    return any("\u0600" <= ch <= "\u06ff" for ch in (s or ""))


def fetch_text(url, timeout=8, max_bytes=520_000, extra_headers=None):
    headers = {
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
        "Accept-Language": "en-AE,en-US;q=0.9,ar-AE;q=0.8",
        "Accept-Encoding": "gzip, deflate",
    }
    if extra_headers:
        headers.update(extra_headers)
    req = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(req, timeout=timeout, context=SSL_CTX) as resp:
        raw = resp.read(max_bytes)
        enc = (resp.headers.get("Content-Encoding") or "").lower()
        if "gzip" in enc or raw[:2] == b"\x1f\x8b":
            try:
                raw = gzip.decompress(raw)
            except Exception:
                pass
        elif "deflate" in enc:
            try:
                raw = zlib.decompress(raw)
            except Exception:
                pass
        return raw.decode("utf-8", errors="ignore")


def parse_meta_map(body):
    out = {}
    for tag in RE_META.findall(body)[:260]:
        k, v = "", ""
        for a, v1, v2 in RE_ATTR.findall(tag):
            al = a.lower()
            val = html.unescape((v1 or v2 or "").strip())
            if al in ("property", "name"):
                k = val.lower()
            elif al == "content":
                v = val
        if k and v and k not in out:
            out[k] = v
    return out


def extract_og_image(body):
    metas = parse_meta_map(body)
    for k in ("og:image", "twitter:image", "og:image:secure_url"):
        val = metas.get(k, "")
        if val.startswith("http"):
            return val
    return ""


def extract_page_title(body):
    m = RE_TITLE.search(body)
    return clean_text(m.group(1)) if m else ""


RE_INSTALLMENT_CTX = re.compile(r'(?i)(?:/\s*mo(?:nth)?|per\s*month|monthly|installment|tabby|tamara|emi|shipping|delivery|from\s+\$|شهري|قسط|أقساط|توصيل|شحن)')


def extract_price_text(text, country):
    tokens = country.get("currencyTokens") or [country["currency"]]

    def match_ok(m, full_text):
        # Inspect immediate context around the matched price to reject installments/shipping
        start = max(0, m.start() - 14)
        end = min(len(full_text), m.end() + 22)
        ctx = full_text[start:end]
        return not RE_INSTALLMENT_CTX.search(ctx)

    for tok in tokens:
        if not tok:
            continue
        esc = re.escape(tok)
        pat1 = rf"(?i)(?:^|[\s(:>•\-|]){esc}\.?\s*([0-9]{{1,3}}(?:,[0-9]{{3}})*(?:\.[0-9]{{1,2}})?|[0-9]{{2,6}}(?:\.[0-9]{{1,2}})?)"
        for m1 in re.finditer(pat1, text):
            p = parse_number(m1.group(1))
            if 15 <= p <= 500000 and match_ok(m1, text):
                return p, country["currency"]

        pat2 = rf"(?i)([0-9]{{1,3}}(?:,[0-9]{{3}})*(?:\.[0-9]{{1,2}})?|[0-9]{{2,6}}(?:\.[0-9]{{1,2}})?)\s*{esc}\.?(?:$|[\s),.<•\-|])"
        for m2 in re.finditer(pat2, text):
            p = parse_number(m2.group(1))
            if 15 <= p <= 500000 and match_ok(m2, text):
                return p, country["currency"]

    # Secondary fallback: USD $ price (ignore tiny $1-$14 shipping/fee noise!)
    pat_usd = r"(?i)(?:\$|USD\s*)([0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?|[0-9]{2,5}(?:\.[0-9]{1,2})?)"
    for m_usd in re.finditer(pat_usd, text):
        p = parse_number(m_usd.group(1))
        if 15 <= p <= 100000 and match_ok(m_usd, text):
            return p, "USD"
    return 0.0, ""


def build_offer(title, raw_price, raw_curr, dom, store_name, link, img, rating, source, country):
    curr = (raw_curr or country["currency"]).strip().upper()
    price = float(raw_price)
    orig_price, orig_curr = 0.0, ""
    if curr == "USD" and country["currency"] != "USD" and country.get("usdToLocal", 1) > 0:
        orig_price = price
        orig_curr = "USD"
        price = round(price * country["usdToLocal"], 2)
        curr = country["currency"]
    title = (title or store_name).strip()
    if len(title) > 130:
        title = title[:127] + "..."
    return {
        "id": f"{dom}-{int(price * 100)}",
        "title": title,
        "price": round(price, 2),
        "currency": curr,
        "originalPrice": orig_price,
        "originalCurrency": orig_curr,
        "store": store_name,
        "domain": dom,
        "url": link,
        "image": img or "",
        "rating": rating or 0,
        "source": source,
        "isAccessory": False,
        "isBestPrice": False,
        "diffVsAvgPct": 0.0,
        "fetchedAt": now_iso(),
    }


def _extract_json_offer_price(offers):
    if isinstance(offers, dict):
        curr = str(offers.get("priceCurrency") or "")
        for k in ("price", "lowPrice"):
            p = parse_float_any(offers.get(k))
            if p > 0:
                return p, curr
        if "offers" in offers:
            return _extract_json_offer_price(offers["offers"])
    elif isinstance(offers, list):
        best_p, best_c = 0.0, ""
        for item in offers:
            p, c = _extract_json_offer_price(item)
            if p > 0 and (best_p == 0 or p < best_p):
                best_p, best_c = p, c
        return best_p, best_c
    return 0.0, ""


def _extract_json_img(img):
    if isinstance(img, str) and img.startswith("http"):
        return img
    if isinstance(img, list):
        for it in img:
            r = _extract_json_img(it)
            if r:
                return r
    if isinstance(img, dict):
        u = str(img.get("url") or "")
        if u.startswith("http"):
            return u
    return ""


def _walk_jsonld(node, cand, dom, store_name, country):
    if isinstance(node, list):
        for it in node:
            res = _walk_jsonld(it, cand, dom, store_name, country)
            if res:
                return res
    elif isinstance(node, dict):
        if "@graph" in node:
            res = _walk_jsonld(node["@graph"], cand, dom, store_name, country)
            if res:
                return res
        typ = str(node.get("@type") or "").lower()
        if "product" in typ or "offers" in node:
            p, c = _extract_json_offer_price(node.get("offers"))
            if p > 0:
                name = html.unescape(str(node.get("name") or cand.get("title") or ""))
                img = _extract_json_img(node.get("image"))
                rating = 0.0
                ar = node.get("aggregateRating")
                if isinstance(ar, dict):
                    rv = parse_float_any(ar.get("ratingValue"))
                    if 0 < rv <= 5:
                        rating = round(rv, 1)
                return build_offer(name, p, c, dom, store_name, cand["url"], img, rating, "json_ld", country)
    return None


NOISE_TITLE_PHRASES = [
    "best ", "top 10", "top 5", "review", " vs ", "compare ", "comparison",
    "all mobile", "shop all", "category", "deals & offers", "مراجعة", "مقارنة", "أفضل ",
]

VARIANT_MODIFIERS = {"max", "ultra", "plus", "mini", "lite", "fe", "pro", "air", "slim", "se", "fold", "flip"}

STOP_WORDS = {
    "the", "and", "for", "with", "buy", "price", "online", "uae", "dubai", "abudhabi",
    "aed", "sar", "usd", "new", "original", "official", "best", "cheap", "offer", "sale",
    "في", "من", "عن", "على", "سعر", "شراء", "الامارات", "الإمارات", "دبي", "درهم", "اصلي", "جديد",
}


def normalize_match_text(s):
    s = (s or "").lower()
    # Normalize common Arabic letter forms
    for src_ch, dst_ch in (("أ", "ا"), ("إ", "ا"), ("آ", "ا"), ("ة", "ه"), ("ى", "ي")):
        s = s.replace(src_ch, dst_ch)
    # Preserve decimal numbers like 1.75 while turning other punctuation into spaces
    s = re.sub(r"(?<=\d)\.(?=\d)", "__dot__", s)
    s = re.sub(r"[^a-z0-9\u0600-\u06ff_]+", " ", s)
    s = s.replace("__dot__", ".")
    return RE_SPACE.sub(" ", s).strip()


def extract_query_tokens(query):
    norm = normalize_match_text(query)
    raw_tokens = [t for t in norm.split() if len(t) >= 1 and t not in STOP_WORDS]
    critical = []
    regular = []
    for tok in raw_tokens:
        has_digit = any(c.isdigit() for c in tok)
        if has_digit or tok in VARIANT_MODIFIERS:
            critical.append(tok)
        elif len(tok) >= 2:
            regular.append(tok)
    return critical, regular


def is_relevant_offer(query, title, url="", strict_variant=True):
    """Strict relevance gate ensuring returned cards actually match the searched product."""
    if not query or not title:
        return False
    t_norm = normalize_match_text(title)
    u_norm = normalize_match_text(urllib.parse.unquote(url or ""))
    combined = f"{t_norm} {u_norm}"

    # Reject obvious article / review / comparison / generic category pages
    t_lower = title.lower()
    if any(np in t_lower for np in NOISE_TITLE_PHRASES):
        return False

    critical, regular = extract_query_tokens(query)
    title_words = set(t_norm.split())
    combined_words = set(combined.split())

    def token_present(tok, word_set, full_str):
        if tok in word_set:
            return True
        # Handle glued model/unit tokens like "1.75inch", "esp32s3", "wh1000xm5", "256gb"
        if "." in tok or len(tok) >= 3:
            if tok in full_str.replace(" ", ""):
                return True
        return False

    # 1. ALL critical tokens (model numbers like 16, 1.75, s25, xm5, esp32, s3, pro) MUST appear!
    for ct in critical:
        if not token_present(ct, title_words, t_norm) and not token_present(ct, combined_words, combined):
            return False

    # 2. Brand / core words: require at least 70% in title/url
    if regular:
        matched_title = sum(1 for rt in regular if token_present(rt, title_words, t_norm))
        matched_any = sum(1 for rt in regular if token_present(rt, combined_words, combined))
        if matched_title == 0 and matched_any == 0:
            return False
        need = len(regular) if len(regular) <= 2 else max(2, int(len(regular) * 0.65))
        if matched_any < need:
            return False

    # 3. Variant mismatch guard: e.g. user searched "iPhone 16 Pro", reject "iPhone 16 Pro Max" in strict mode
    if strict_variant:
        q_words = set(normalize_match_text(query).split())
        conflicting = ("max", "ultra", "plus", "mini", "lite", "fe")
        for mod in conflicting:
            if mod in title_words and mod not in q_words:
                return False

    return True


def inspect_candidate(cand, country, query=""):
    url = cand["url"]
    dom = extract_domain(url)
    store_name = friendly_store(dom)

    # Pre-check search title + snippet relevance before wasting network time on unrelated pages!
    cand_title = cand.get("title", "")
    if query and cand_title and not is_relevant_offer(query, cand_title, url, strict_variant=False):
        return None

    # First check snippet price as backup before network fetch
    snippet_text = f"{cand_title} {cand.get('snippet', '')}".strip()
    snip_p, snip_c = extract_price_text(snippet_text, country)

    try:
        body = fetch_text(url, timeout=6)
    except Exception:
        body = ""

    if len(body) > 200:
        # 1. Schema.org JSON-LD (Gold standard across UAE & global e-commerce!)
        for raw_json in RE_JSONLD.findall(body)[:12]:
            try:
                parsed = json.loads(raw_json.strip())
                offer = _walk_jsonld(parsed, cand, dom, store_name, country)
                if offer:
                    if query and not is_relevant_offer(query, offer["title"], url, strict_variant=False):
                        continue
                    if not offer["image"]:
                        offer["image"] = extract_og_image(body)
                    return offer
            except Exception:
                continue

        # 2. OpenGraph product meta tags
        metas = parse_meta_map(body)
        for mk in ("product:price:amount", "og:price:amount", "twitter:data1"):
            if mk in metas:
                p = parse_number(metas[mk])
                if p > 0:
                    curr = metas.get("product:price:currency") or metas.get("og:price:currency") or ""
                    title = metas.get("og:title") or cand_title or extract_page_title(body)
                    if query and not is_relevant_offer(query, title, url, strict_variant=False):
                        break
                    return build_offer(title, p, curr, dom, store_name, url, metas.get("og:image", ""), 0, "opengraph", country)

        # 3. Microdata itemprop="price"
        mp = RE_MICRO_PRICE.search(body)
        if mp:
            p = parse_number(mp.group(1))
            if p > 0:
                mc = RE_MICRO_CURR.search(body)
                curr = mc.group(1) if mc else ""
                title = extract_page_title(body) or cand_title
                if not query or is_relevant_offer(query, title, url, strict_variant=False):
                    return build_offer(title, p, curr, dom, store_name, url, extract_og_image(body), 0, "microdata", country)

        # 4. Embedded React/Next.js/Magento JSON price ONLY if page title strictly matches product!
        page_title = extract_page_title(body) or cand_title
        if (not query or is_relevant_offer(query, page_title, url, strict_variant=False)) and (country["currency"].lower() in body.lower() or dom.endswith(".ae")):
            em = RE_JSON_EMBED_PRICE.search(body)
            if em:
                p = parse_number(em.group(1))
                if 10 <= p <= 250000:
                    return build_offer(page_title, p, country["currency"], dom, store_name, url, extract_og_image(body), 0, "embedded_json", country)

        # 5. Contextual currency text on page (only when page title matches!)
        if not query or is_relevant_offer(query, page_title, url, strict_variant=False):
            p, c = extract_price_text(clean_text(body), country)
            if p > 0:
                return build_offer(page_title, p, c, dom, store_name, url, extract_og_image(body), 0, "page_text", country)

    # 6. Snippet fallback (only if candidate title matches the searched product!)
    if snip_p > 0 and (not query or is_relevant_offer(query, cand_title, url, strict_variant=False)):
        return build_offer(cand_title or store_name, snip_p, snip_c, dom, store_name, url, "", 0, "search_snippet", country)
    return None


# ==================== MULTI-ENGINE BROAD OPEN-WEB DISCOVERY ====================

def _query_bing_rss(q, country):
    """Bing RSS XML returns clean direct store URLs + price snippets with zero HTML regex fragility!"""
    u = f"https://www.bing.com/search?q={urllib.parse.quote_plus(q)}&format=rss&cc={country['code']}&setlang=en"
    try:
        xml_text = fetch_text(u, timeout=8, max_bytes=350_000)
        root = ET.fromstring(xml_text)
        out = []
        for item in root.findall(".//item")[:16]:
            title = clean_text(item.findtext("title") or "")
            link = unwrap_redirect_url(item.findtext("link") or "")
            desc = clean_text(item.findtext("description") or "")
            if link.startswith("http"):
                out.append({"url": link, "title": title, "snippet": desc, "src": "bing_rss"})
        return out
    except Exception:
        return []


def _query_bing_web(q, country):
    u = f"https://www.bing.com/search?q={urllib.parse.quote_plus(q)}&setlang=en&cc={country['code']}&count=15"
    try:
        body = fetch_text(u, timeout=8, max_bytes=420_000)
        out = []
        for block in RE_BING_ALGO.findall(body)[:15]:
            m = RE_HREF_TITLE.search(block)
            if not m:
                continue
            link = unwrap_redirect_url(m.group(1))
            title = clean_text(m.group(2))
            snip = clean_text(block)
            if link.startswith("http"):
                out.append({"url": link, "title": title, "snippet": snip, "src": "bing_web"})
        return out
    except Exception:
        return []


def _query_ddg_lite(q):
    u = f"https://lite.duckduckgo.com/lite/?q={urllib.parse.quote_plus(q)}"
    try:
        body = fetch_text(u, timeout=8, max_bytes=300_000)
        out = []
        for href, title, snip in RE_DDG_LITE.findall(body)[:15]:
            link = unwrap_redirect_url(href)
            if link.startswith("http"):
                out.append({"url": link, "title": clean_text(title), "snippet": clean_text(snip), "src": "ddg_lite"})
        if not out:
            for href, title, snip in RE_DDG_HTML.findall(body)[:15]:
                link = unwrap_redirect_url(href)
                if link.startswith("http"):
                    out.append({"url": link, "title": clean_text(title), "snippet": clean_text(snip), "src": "ddg_html"})
        return out
    except Exception:
        return []


def _query_yahoo(q):
    u = f"https://search.yahoo.com/search?p={urllib.parse.quote_plus(q)}"
    try:
        body = fetch_text(u, timeout=8, max_bytes=320_000)
        out = []
        for href, title, snip in RE_YAHOO.findall(body)[:12]:
            link = unwrap_redirect_url(href)
            if link.startswith("http"):
                out.append({"url": link, "title": clean_text(title), "snippet": clean_text(snip), "src": "yahoo"})
        return out
    except Exception:
        return []


def _query_noon_uae(query, country):
    """Direct public catalog lookup for Noon UAE (fast JSON with images & ratings)."""
    if country["code"] not in ("AE", "SA", "EG"):
        return []
    locale_map = {"AE": "en-ae", "SA": "en-sa", "EG": "en-eg"}
    loc = locale_map[country["code"]]
    u = f"https://www.noon.com/_svc/catalog/api/v3/u/search?q={urllib.parse.quote_plus(query)}"
    try:
        raw = fetch_text(u, timeout=7, max_bytes=350_000, extra_headers={
            "x-locale": loc,
            "Accept": "application/json",
            "Referer": f"https://www.noon.com/{country['code'].lower()}-en/",
        })
        data = json.loads(raw)
        hits = data.get("hits") or []
        out = []
        for h in hits[:6]:
            price = parse_float_any(h.get("sale_price") or h.get("price"))
            if price <= 0:
                continue
            title = str(h.get("name") or "")
            sku = str(h.get("sku") or "")
            url_slug = str(h.get("url") or sku)
            link = f"https://www.noon.com/{country['code'].lower()}-en/{url_slug}/{sku}/p/" if sku else f"https://www.noon.com/{country['code'].lower()}-en/"
            img_key = str(h.get("image_key") or "")
            img = f"https://f.nooncdn.com/p/{img_key}.jpg?format=jpg&width=400" if img_key else ""
            rating = parse_float_any((h.get("product_rating") or {}).get("value") if isinstance(h.get("product_rating"), dict) else 0)
            out.append(build_offer(title, price, country["currency"], "noon.com", f"Noon {country['code']}", link, img, round(rating, 1), "noon_api", country))
        return out
    except Exception:
        return []


def _query_pricena_uae(query, country):
    """Pricena UAE aggregates dozens of UAE online stores in AED."""
    if country["code"] not in ("AE", "SA", "EG", "KW", "QA"):
        return []
    sub = {"AE": "ae", "SA": "sa", "EG": "eg", "KW": "kw", "QA": "qa"}[country["code"]]
    u = f"https://{sub}.pricena.com/en/search?s={urllib.parse.quote_plus(query)}"
    try:
        body = fetch_text(u, timeout=7, max_bytes=400_000)
        offers = []
        # Look for product items with data/link & AED price in Pricena HTML
        for m in re.finditer(r'(?is)<a[^>]+href="(https?://[^"]*pricena\.com/en/product/[^"]+)"[^>]*title="([^"]+)"[^>]*>.*?([0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?)\s*(?:AED|SAR|EGP|KWD|QAR)', body):
            p = parse_number(m.group(3))
            if p >= 5:
                offers.append(build_offer(clean_text(m.group(2)), p, country["currency"], f"{sub}.pricena.com", f"Pricena {country['code']}", m.group(1), "", 0, "pricena", country))
            if len(offers) >= 5:
                break
        return offers
    except Exception:
        return []


def is_refurbished_offer(title, store_name="", domain="", extra_flag=False):
    if extra_flag:
        return True
    dom = (domain or "").lower()
    if any(dom == d or dom.endswith("." + d) for d in REFURBISHED_DOMAINS):
        return True
    combined = f"{title or ''} {store_name or ''}".lower()
    for w in REFURBISHED_WORDS:
        if w in combined:
            return True
    return False


def send_telegram_message(bot_token, chat_id, text):
    token = (bot_token or "").strip()
    cid = (chat_id or "").strip()
    if not token or not cid:
        return False, "يرجى إدخال Bot Token و Chat ID أولاً"
    url = f"https://api.telegram.org/bot{token}/sendMessage"
    payload = json.dumps({
        "chat_id": cid,
        "text": text,
        "parse_mode": "HTML",
        "disable_web_page_preview": False,
    }).encode("utf-8")
    req = urllib.request.Request(url, data=payload, headers={"Content-Type": "application/json"}, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=10, context=SSL_CTX) as resp:
            data = json.loads(resp.read().decode("utf-8"))
            if data.get("ok"):
                return True, "تم إرسال رسالة تيليجرام بنجاح ✓"
            return False, str(data.get("description") or "فشل إرسال الرسالة")
    except Exception as e:
        return False, f"تعذر الاتصال بتيليجرام: {e}"


def _search_serper(query, country, api_key):
    payload = json.dumps({"q": query, "gl": country["code"].lower(), "hl": "en", "num": 24}).encode("utf-8")
    req = urllib.request.Request(
        "https://google.serper.dev/shopping",
        data=payload,
        headers={"X-API-KEY": api_key, "Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=10, context=SSL_CTX) as resp:
        data = json.loads(resp.read().decode("utf-8"))
    offers = []
    for it in data.get("shopping", []):
        p, c = extract_price_text(it.get("price", ""), country)
        if p <= 0:
            p = parse_number(it.get("price", ""))
            c = country["currency"]
        if p <= 0:
            continue
        link = it.get("link", "")
        dom = extract_domain(link)
        store = it.get("source") or friendly_store(dom)
        title = it.get("title", "")
        o = build_offer(title, p, c, dom, store, link, it.get("imageUrl", ""), it.get("rating", 0), "serper_shopping", country)
        extra_refurb = bool(it.get("secondHand")) or "used" in str(it.get("condition") or "").lower() or "refurb" in str(it.get("condition") or "").lower()
        o["isRefurbished"] = is_refurbished_offer(title, store, dom, extra_refurb)
        offers.append(o)
    return offers


def analyze_offers(query, offers):
    an = {
        "offerCount": len(offers), "coreOfferCount": 0, "accessoryCount": 0, "refurbishedCount": 0,
        "lowestPrice": 0.0, "highestPrice": 0.0, "averagePrice": 0.0,
        "medianPrice": 0.0, "potentialSaving": 0.0, "spreadPct": 0.0,
        "buySignal": "unknown", "signalReasonAr": "", "signalReasonEn": "",
        "bestStore": "", "bestUrl": "",
    }
    if not offers:
        return an

    ql = query.lower()
    wants_acc = any(w in ql for w in ACCESSORY_WORDS)
    wants_refurb = any(w in ql for w in REFURBISHED_WORDS)
    offers.sort(key=lambda x: x["price"])
    prices = [o["price"] for o in offers]
    upper = prices[len(prices) // 3:] if len(prices) >= 4 else prices
    upper_med = upper[len(upper) // 2]

    core_prices = []
    acc_count = 0
    refurb_count = 0
    for o in offers:
        tl = o["title"].lower()
        is_acc = False
        if not wants_acc:
            if any(w in tl for w in ACCESSORY_WORDS):
                is_acc = True
            elif len(offers) >= 4 and o["price"] < upper_med * 0.28:
                is_acc = True
        o["isAccessory"] = is_acc

        is_ref = is_refurbished_offer(o["title"], o.get("store", ""), o.get("domain", ""), bool(o.get("isRefurbished")))
        o["isRefurbished"] = is_ref

        if is_acc:
            acc_count += 1
        elif is_ref and not wants_refurb:
            refurb_count += 1
        else:
            core_prices.append(o["price"])

    # Fallback if every single offer was refurbished or accessory
    if not core_prices:
        for o in offers:
            if not o["isAccessory"]:
                core_prices.append(o["price"])
    if not core_prices:
        for o in offers:
            o["isAccessory"] = False
            core_prices.append(o["price"])

    core_prices.sort()
    avg = sum(core_prices) / len(core_prices)
    med = core_prices[len(core_prices) // 2]
    low, high = core_prices[0], core_prices[-1]

    an["coreOfferCount"] = len(core_prices)
    an["accessoryCount"] = acc_count
    an["refurbishedCount"] = refurb_count
    an["lowestPrice"] = round(low, 2)
    an["highestPrice"] = round(high, 2)
    an["averagePrice"] = round(avg, 2)
    an["medianPrice"] = round(med, 2)
    an["potentialSaving"] = round(avg - low, 2)
    an["spreadPct"] = round(((high - low) / low) * 100, 1) if low > 0 else 0.0

    best_done = False
    for o in offers:
        o["diffVsAvgPct"] = round(((o["price"] - avg) / avg) * 100, 1) if avg > 0 else 0.0
        eligible_best = (not o["isAccessory"]) and (wants_refurb or not o["isRefurbished"])
        if eligible_best and not best_done:
            o["isBestPrice"] = True
            best_done = True
            an["bestStore"] = o["store"]
            an["bestUrl"] = o["url"]
        else:
            o["isBestPrice"] = False

    if not best_done and offers:
        offers[0]["isBestPrice"] = True
        an["bestStore"] = offers[0]["store"]
        an["bestUrl"] = offers[0]["url"]

    saving_pct = ((avg - low) / avg) * 100 if avg > 0 else 0.0
    if saving_pct >= 10:
        an["buySignal"] = "great"
        an["signalReasonAr"] = f"فرصة شراء ممتازة (جديد)! أرخص متجر ({an['bestStore']}) أقل من متوسط السوق بـ {saving_pct:.1f}%"
        an["signalReasonEn"] = f"Great deal (New)! Best store ({an['bestStore']}) is {saving_pct:.1f}% below market average"
    elif saving_pct >= 3:
        an["buySignal"] = "fair"
        an["signalReasonAr"] = f"سعر عادل ومناسب — يمكنك الشراء من {an['bestStore']} أو تتبّع السعر لانتظار عرض أقوى"
        an["signalReasonEn"] = f"Fair market price — buy from {an['bestStore']} or track for a deeper drop"
    else:
        an["buySignal"] = "high"
        an["signalReasonAr"] = "الأسعار متقاربة ومرتفعة نسبياً — يُنصح بتتبّع المنتج وانتظار انخفاض السعر"
        an["signalReasonEn"] = "Prices are tightly clustered — track this product to catch the next discount"
    return an


def search_open_web(query, country, serper_key="", on_serper_call=None):
    t0 = time.time()
    query = (query or "").strip()
    res = {
        "query": query, "country": country, "mode": "free_open_web",
        "offers": [], "analysis": analyze_offers(query, []),
        "durationMs": 0, "fromCache": False, "cacheAgeSec": 0, "searchedAt": now_iso(),
    }
    if not query:
        res["warning"] = "يرجى كتابة اسم منتج للبحث"
        return res

    if serper_key:
        try:
            offers = _search_serper(query, country, serper_key)
            if on_serper_call:
                on_serper_call()
            if offers:
                res["mode"] = "serper_shopping"
                res["offers"] = offers
                res["analysis"] = analyze_offers(query, offers)
                res["durationMs"] = int((time.time() - t0) * 1000)
                return res
        except Exception:
            pass

    queries = [
        f'"{query}" {country["querySuffixEn"]}',
        f"{query} {country['querySuffixEn']}",
        f'"{query}" buy online {country["nameEn"]}',
    ]
    if contains_arabic(query) and country.get("querySuffixAr"):
        queries.append(f"{query} {country['querySuffixAr']}")

    raw_cands = []
    direct_offers = []

    with concurrent.futures.ThreadPoolExecutor(max_workers=12) as ex:
        cand_futs = []
        for q in queries:
            cand_futs.append(ex.submit(_query_bing_rss, q, country))
            cand_futs.append(ex.submit(_query_bing_web, q, country))
            cand_futs.append(ex.submit(_query_ddg_lite, q))
            cand_futs.append(ex.submit(_query_yahoo, q))
        direct_futs = [
            ex.submit(_query_noon_uae, query, country),
            ex.submit(_query_pricena_uae, query, country),
        ]
        for f in concurrent.futures.as_completed(cand_futs, timeout=13):
            try:
                raw_cands.extend(f.result())
            except Exception:
                pass
        for f in concurrent.futures.as_completed(direct_futs, timeout=10):
            try:
                direct_offers.extend(f.result())
            except Exception:
                pass

    seen_url, dom_count, cands = set(), {}, []
    for c in raw_cands:
        u = unwrap_redirect_url(c.get("url") or "")
        if not u.startswith(("http://", "https://")) or u in seen_url:
            continue
        dom = extract_domain(u)
        if not dom or is_blocked(dom) or dom_count.get(dom, 0) >= 2:
            continue
        if c.get("title") and not is_relevant_offer(query, c["title"], u, strict_variant=False):
            continue
        seen_url.add(u)
        dom_count[dom] = dom_count.get(dom, 0) + 1
        c["url"] = u
        cands.append(c)
        if len(cands) >= 18:
            break

    raw_offers, seen_key = [], set()
    for o in direct_offers:
        if not is_relevant_offer(query, o["title"], o["url"], strict_variant=False):
            continue
        key = f"{o['domain']}|{round(o['price'])}"
        if key not in seen_key:
            seen_key.add(key)
            raw_offers.append(o)

    with concurrent.futures.ThreadPoolExecutor(max_workers=10) as ex:
        futs = [ex.submit(inspect_candidate, c, country, query) for c in cands]
        for f in concurrent.futures.as_completed(futs, timeout=14):
            try:
                o = f.result()
                if o and o["price"] > 0 and is_relevant_offer(query, o["title"], o["url"], strict_variant=False):
                    key = f"{o['domain']}|{round(o['price'])}"
                    if key not in seen_key:
                        seen_key.add(key)
                        raw_offers.append(o)
            except Exception:
                pass

    strict_offers = [o for o in raw_offers if is_relevant_offer(query, o["title"], o["url"], strict_variant=True)]
    offers = strict_offers if len(strict_offers) >= 2 else raw_offers

    if not offers:
        res["warning"] = "لم يتم العثور على عروض مطابقة تماماً لهذا الاسم حالياً — جرّب اسم المنتج بشكل أوضح بالإنجليزية (مثلاً: iPhone 16 Pro 256GB) أو الصق رابط المنتج مباشرة."
    res["offers"] = offers
    res["analysis"] = analyze_offers(query, offers)
    res["durationMs"] = int((time.time() - t0) * 1000)
    return res


CACHE_TTL_SEC = 1800  # 30 minutes Smart Cache!


class LocalStore:
    def __init__(self, path):
        self.path = Path(path)
        self.lock = threading.RLock()
        cur_month = datetime.now().strftime("%Y-%m")
        self.db = {
            "settings": {
                "defaultCountry": "AE", "lang": "ar", "theme": "dark",
                "checkIntervalMinutes": 360, "notificationsEnabled": True,
                "serperApiKey": "",
                "telegramEnabled": False, "telegramBotToken": "", "telegramChatId": "",
                "cacheMinutes": 30,
                "countries": default_countries(),
            },
            "serperUsage": {
                "month": cur_month, "monthCount": 0, "totalCount": 0, "freeLimit": 2500, "cacheHits": 0,
            },
            "searchCache": {},
            "tracked": [],
            "recent": [],
        }
        self._load()

    def _load(self):
        if self.path.exists():
            try:
                loaded = json.loads(self.path.read_text(encoding="utf-8"))
                if isinstance(loaded, dict):
                    if isinstance(loaded.get("settings"), dict):
                        self.db["settings"].update(loaded["settings"])
                    if not self.db["settings"].get("countries"):
                        self.db["settings"]["countries"] = default_countries()
                    if isinstance(loaded.get("serperUsage"), dict):
                        self.db["serperUsage"].update(loaded["serperUsage"])
                    if isinstance(loaded.get("searchCache"), dict):
                        self.db["searchCache"] = loaded["searchCache"]
                    if isinstance(loaded.get("tracked"), list):
                        self.db["tracked"] = loaded["tracked"]
                    if isinstance(loaded.get("recent"), list):
                        self.db["recent"] = loaded["recent"]
                    # Reset monthly counter if month rolled over
                    cur_month = datetime.now().strftime("%Y-%m")
                    if self.db["serperUsage"].get("month") != cur_month:
                        self.db["serperUsage"]["month"] = cur_month
                        self.db["serperUsage"]["monthCount"] = 0
            except Exception:
                pass

    def _save(self):
        tmp = self.path.with_suffix(".json.tmp")
        tmp.write_text(json.dumps(self.db, ensure_ascii=False, indent=2), encoding="utf-8")
        tmp.replace(self.path)

    def snapshot(self):
        with self.lock:
            snap = json.loads(json.dumps(self.db))
            # Don't bloat /api/state payload with full cached search responses; send cacheCount only
            snap["cacheCount"] = len(snap.get("searchCache") or {})
            snap.pop("searchCache", None)
            return snap

    def get_country(self, code):
        with self.lock:
            code = (code or "AE").upper()
            for c in self.db["settings"]["countries"]:
                if c["code"].upper() == code:
                    return dict(c)
            return dict(self.db["settings"]["countries"][0])

    def update_settings(self, nxt):
        with self.lock:
            s = self.db["settings"]
            for k in (
                "defaultCountry", "lang", "theme", "checkIntervalMinutes", "notificationsEnabled",
                "serperApiKey", "telegramEnabled", "telegramBotToken", "telegramChatId", "cacheMinutes",
            ):
                if k in nxt:
                    s[k] = nxt[k]
            if nxt.get("countries"):
                s["countries"] = nxt["countries"]
            self._save()
            return dict(s)

    def increment_serper_usage(self):
        with self.lock:
            cur_month = datetime.now().strftime("%Y-%m")
            u = self.db["serperUsage"]
            if u.get("month") != cur_month:
                u["month"] = cur_month
                u["monthCount"] = 0
            u["monthCount"] = int(u.get("monthCount") or 0) + 1
            u["totalCount"] = int(u.get("totalCount") or 0) + 1
            self._save()
            return dict(u)

    def _cache_key(self, query, country_code, has_serper):
        mode = "serper" if has_serper else "free"
        return f"{normalize_match_text(query)}|{country_code.upper()}|{mode}"

    def get_cached_search(self, query, country_code, has_serper):
        with self.lock:
            key = self._cache_key(query, country_code, has_serper)
            entry = (self.db.get("searchCache") or {}).get(key)
            if not entry:
                return None
            ttl = max(60, int(self.db["settings"].get("cacheMinutes") or 30) * 60)
            age = time.time() - float(entry.get("ts") or 0)
            if age > ttl:
                self.db["searchCache"].pop(key, None)
                return None
            self.db["serperUsage"]["cacheHits"] = int(self.db["serperUsage"].get("cacheHits") or 0) + 1
            self._save()
            res = json.loads(json.dumps(entry["response"]))
            res["fromCache"] = True
            res["cacheAgeSec"] = int(age)
            res["durationMs"] = 2
            return res

    def set_cached_search(self, query, country_code, has_serper, response):
        with self.lock:
            cache = self.db.setdefault("searchCache", {})
            key = self._cache_key(query, country_code, has_serper)
            cache[key] = {"ts": time.time(), "response": response}
            # Trim oldest entries if > 30
            if len(cache) > 30:
                oldest = sorted(cache.items(), key=lambda kv: kv[1].get("ts", 0))[:len(cache) - 30]
                for k, _ in oldest:
                    cache.pop(k, None)
            self._save()

    def clear_cache(self):
        with self.lock:
            self.db["searchCache"] = {}
            self._save()

    def add_or_toggle_country(self, c):
        with self.lock:
            c["code"] = (c.get("code") or "").upper().strip()
            c["currency"] = (c.get("currency") or "").upper().strip()
            if not c.get("currencyTokens"):
                c["currencyTokens"] = [c["currency"], c.get("currencySymbol", "")]
            cs = self.db["settings"]["countries"]
            for ex in cs:
                if ex["code"] == c["code"]:
                    ex["enabled"] = bool(c.get("enabled", True))
                    self._save()
                    return list(cs)
            if c["code"]:
                c["enabled"] = True
                cs.append(c)
                self._save()
            return list(cs)

    def record_recent(self, rec):
        with self.lock:
            out = [rec]
            for old in self.db["recent"]:
                if old["query"].lower() == rec["query"].lower() and old["countryCode"] == rec["countryCode"]:
                    continue
                out.append(old)
                if len(out) >= 12:
                    break
            self.db["recent"] = out
            self._save()

    @staticmethod
    def _recompute(p):
        hist = p.get("history") or []
        if not hist:
            return
        vals = [h["price"] for h in hist]
        low, high, avg = min(vals), max(vals), sum(vals) / len(vals)
        cur, first = vals[-1], vals[0]
        p["currentPrice"] = round(cur, 2)
        p["lowestPrice"] = round(low, 2)
        p["highestPrice"] = round(high, 2)
        p["averagePrice"] = round(avg, 2)
        p["changePct"] = round(((cur - first) / first) * 100, 1) if first > 0 else 0.0
        tp = float(p.get("targetPrice") or 0)
        p["alertTriggered"] = tp > 0 and cur <= tp
        if cur <= low * 1.03 or (avg > 0 and cur <= avg * 0.93):
            p["buySignal"] = "great"
        elif avg > 0 and cur <= avg * 1.03:
            p["buySignal"] = "fair"
        else:
            p["buySignal"] = "high"

    def add_tracked(self, item):
        with self.lock:
            now = now_iso()
            item.setdefault("id", f"trk-{int(time.time() * 1000)}")
            item.setdefault("createdAt", now)
            item["lastCheckedAt"] = now
            if not item.get("history") and (item.get("currentPrice") or 0) > 0:
                item["history"] = [{
                    "timestamp": now,
                    "price": round(float(item["currentPrice"]), 2),
                    "avgPrice": round(float(item.get("averagePrice") or item["currentPrice"]), 2),
                    "store": item.get("bestStore", ""),
                    "url": item.get("bestUrl", ""),
                }]
            self._recompute(item)
            self.db["tracked"].insert(0, item)
            self._save()
            return item

    def update_target(self, tid, target_price):
        with self.lock:
            for p in self.db["tracked"]:
                if p["id"] == tid:
                    p["targetPrice"] = round(float(target_price or 0), 2)
                    self._recompute(p)
                    self._save()
                    return p
            return None

    def delete_tracked(self, tid):
        with self.lock:
            self.db["tracked"] = [p for p in self.db["tracked"] if p["id"] != tid]
            self._save()

    def record_point(self, tid, price, avg_price, store_name, best_url, img):
        with self.lock:
            for p in self.db["tracked"]:
                if p["id"] == tid:
                    now = now_iso()
                    p["lastCheckedAt"] = now
                    if price > 0:
                        p["bestStore"] = store_name or p.get("bestStore", "")
                        p["bestUrl"] = best_url or p.get("bestUrl", "")
                        if img and not p.get("image"):
                            p["image"] = img
                        p.setdefault("history", []).append({
                            "timestamp": now,
                            "price": round(price, 2),
                            "avgPrice": round(avg_price or price, 2),
                            "store": p["bestStore"],
                            "url": p["bestUrl"],
                        })
                        p["history"] = p["history"][-120:]
                    self._recompute(p)
                    self._save()
                    return p
            return None

    def seed_demo(self):
        with self.lock:
            now = datetime.now(timezone.utc).astimezone()
            def mk_hist(vals, st, u):
                pts = []
                for idx, v in enumerate(vals):
                    ts = (now.timestamp() - (len(vals) - 1 - idx) * 86400)
                    iso = datetime.fromtimestamp(ts).astimezone().isoformat(timespec="seconds")
                    pts.append({"timestamp": iso, "price": v, "avgPrice": round(v * 1.08, 2), "store": st, "url": u})
                return pts

            demos = [
                {"id": "demo-iphone16pro", "title": "Apple iPhone 16 Pro 256GB (UAE Version)", "query": "iPhone 16 Pro 256GB", "trackMode": "search", "countryCode": "AE", "currency": "AED", "bestStore": "Noon UAE", "bestUrl": "https://www.noon.com/uae-en/", "targetPrice": 4200, "currentPrice": 4149, "createdAt": now_iso(), "lastCheckedAt": now_iso(), "history": mk_hist([4599, 4549, 4490, 4399, 4320, 4249, 4199, 4149], "Noon UAE", "https://www.noon.com/uae-en/")},
                {"id": "demo-esp32amoled", "title": 'Waveshare ESP32-S3 1.75" AMOLED Aluminum Case', "query": "ESP32-S3 Touch AMOLED 1.75", "trackMode": "search", "countryCode": "AE", "currency": "AED", "bestStore": "Amazon.ae", "bestUrl": "https://www.amazon.ae/", "targetPrice": 155, "currentPrice": 168, "createdAt": now_iso(), "lastCheckedAt": now_iso(), "history": mk_hist([189, 185, 179, 182, 174, 170, 168], "Amazon.ae", "https://www.amazon.ae/")},
                {"id": "demo-sonywh", "title": "Sony WH-1000XM5 Wireless Noise Cancelling Headphones", "query": "Sony WH-1000XM5", "trackMode": "search", "countryCode": "AE", "currency": "AED", "bestStore": "Sharaf DG", "bestUrl": "https://uae.sharafdg.com/", "targetPrice": 1050, "currentPrice": 1249, "createdAt": now_iso(), "lastCheckedAt": now_iso(), "history": mk_hist([1149, 1179, 1199, 1210, 1229, 1249], "Sharaf DG", "https://uae.sharafdg.com/")},
            ]
            existing_ids = {t["id"] for t in self.db["tracked"]}
            for d in demos:
                self._recompute(d)
                if d["id"] not in existing_ids:
                    self.db["tracked"].append(d)
            self._save()
            return list(self.db["tracked"])


def launch_desktop_window(app_url):
    if sys.platform == "win32":
        for exe in (
            r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
            r"C:\Program Files\Microsoft\Edge\Application\msedge.exe",
            r"C:\Program Files\Google\Chrome\Application\chrome.exe",
            r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe",
        ):
            if os.path.exists(exe):
                try:
                    subprocess.Popen([exe, f"--app={app_url}", "--window-size=1280,840"])
                    return
                except Exception:
                    pass
    webbrowser.open(app_url)


def run_server(port=0, open_browser=True):
    store = LocalStore(DATA_FILE)
    last_offers_lock = threading.Lock()
    last_offers = []

    def maybe_notify_telegram(item, prev_triggered, prev_price):
        snap = store.snapshot()
        s = snap["settings"]
        if not s.get("telegramEnabled"):
            return
        if not item or not item.get("alertTriggered"):
            return
        # Send if newly reached target OR dropped further below previous alerted price
        cur_p = float(item.get("currentPrice") or 0)
        if prev_triggered and prev_price > 0 and cur_p >= prev_price:
            return
        msg = (
            f"🔥 <b>انخفاض سعر — رادار الأسعار (PriceRadar)</b>\n\n"
            f"📦 <b>المنتج:</b> {html.escape(item.get('title', ''))}\n"
            f"💰 <b>السعر الجديد:</b> {cur_p:,.2f} {item.get('currency', 'AED')}\n"
            f"🎯 <b>السعر المستهدف:</b> {float(item.get('targetPrice') or 0):,.2f} {item.get('currency', 'AED')}\n"
            f"🏪 <b>المتجر:</b> {html.escape(item.get('bestStore', ''))}\n"
            f"🔗 <a href=\"{item.get('bestUrl', '')}\">فتح العرض في المتجر</a>"
        )
        send_telegram_message(s.get("telegramBotToken", ""), s.get("telegramChatId", ""), msg)

    def refresh_one(tid):
        snap = store.snapshot()
        item = next((t for t in snap["tracked"] if t["id"] == tid), None)
        if not item:
            return None, "not found"
        prev_triggered = bool(item.get("alertTriggered"))
        prev_price = float(item.get("currentPrice") or 0)
        country = store.get_country(item.get("countryCode", "AE"))
        if item.get("trackMode") == "url" and item.get("directUrl"):
            o = inspect_candidate({"url": item["directUrl"], "title": item["title"]}, country)
            if not o:
                return item, "لم نتمكن من تحديث السعر من هذا الرابط حالياً"
            updated = store.record_point(tid, o["price"], o["price"], o["store"], o["url"], o["image"])
            maybe_notify_telegram(updated, prev_triggered, prev_price)
            return updated, None
        skey = snap["settings"].get("serperApiKey", "").strip()
        res = search_open_web(item["query"], country, skey, on_serper_call=store.increment_serper_usage)
        if not res["offers"] or res["analysis"]["lowestPrice"] <= 0:
            return item, "لم يتم العثور على تحديث سعر حالياً"
        store.set_cached_search(item["query"], country["code"], bool(skey), res)
        best_img = next((o["image"] for o in res["offers"] if o.get("isBestPrice") and o.get("image")), "")
        updated = store.record_point(
            tid,
            res["analysis"]["lowestPrice"],
            res["analysis"]["averagePrice"],
            res["analysis"]["bestStore"],
            res["analysis"]["bestUrl"],
            best_img,
        )
        maybe_notify_telegram(updated, prev_triggered, prev_price)
        return updated, None

    def bg_loop():
        while True:
            mins = max(5, int(store.snapshot()["settings"].get("checkIntervalMinutes") or 360))
            time.sleep(mins * 60)
            for it in store.snapshot()["tracked"]:
                try:
                    refresh_one(it["id"])
                except Exception:
                    pass

    threading.Thread(target=bg_loop, daemon=True).start()

    class Handler(SimpleHTTPRequestHandler):
        def __init__(self, *args, **kwargs):
            super().__init__(*args, directory=str(WEB_DIR), **kwargs)

        def log_message(self, fmt, *args):
            pass

        def _send_json(self, payload, status=200):
            raw = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)

        def _read_json(self):
            ln = int(self.headers.get("Content-Length") or 0)
            if ln <= 0:
                return {}
            return json.loads(self.rfile.read(ln).decode("utf-8"))

        def do_GET(self):
            nonlocal last_offers
            parsed = urllib.parse.urlparse(self.path)
            if parsed.path == "/api/state":
                return self._send_json(store.snapshot())
            if parsed.path == "/api/tracked":
                return self._send_json({"tracked": store.snapshot()["tracked"]})
            if parsed.path == "/api/search":
                qs = urllib.parse.parse_qs(parsed.query)
                q = (qs.get("q") or [""])[0]
                cc = (qs.get("country") or [store.snapshot()["settings"]["defaultCountry"]])[0]
                nocache = (qs.get("nocache") or ["0"])[0] == "1"
                country = store.get_country(cc)
                skey = store.snapshot()["settings"].get("serperApiKey", "").strip()

                res = None
                if not nocache and q.strip():
                    res = store.get_cached_search(q, country["code"], bool(skey))
                if res is None:
                    res = search_open_web(q, country, skey, on_serper_call=store.increment_serper_usage)
                    if res["offers"]:
                        store.set_cached_search(q, country["code"], bool(skey), res)

                with last_offers_lock:
                    last_offers = res["offers"]
                if res["offers"]:
                    store.record_recent({
                        "query": q, "countryCode": country["code"],
                        "lowestPrice": res["analysis"]["lowestPrice"],
                        "currency": country["currency"],
                        "offerCount": len(res["offers"]),
                        "searchedAt": res["searchedAt"],
                    })
                return self._send_json(res)
            if parsed.path == "/api/export-csv":
                with last_offers_lock:
                    copy_offers = list(last_offers)
                buf = io.StringIO()
                buf.write("\ufeff")
                w = csv.writer(buf)
                w.writerow(["Store", "Title", "Price", "Currency", "VsAverage%", "Condition", "Accessory", "Rating", "URL"])
                for o in copy_offers:
                    cond = "Refurbished/Used" if o.get("isRefurbished") else "New"
                    w.writerow([o["store"], o["title"], f"{o['price']:.2f}", o["currency"], f"{o['diffVsAvgPct']:.1f}%", cond, o["isAccessory"], o["rating"], o["url"]])
                raw = buf.getvalue().encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "text/csv; charset=utf-8")
                self.send_header("Content-Disposition", 'attachment; filename="priceradar_prices.csv"')
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
                return
            return super().do_GET()

        def do_POST(self):
            nonlocal last_offers
            parsed = urllib.parse.urlparse(self.path)
            body = self._read_json()
            if parsed.path == "/api/settings":
                return self._send_json(store.update_settings(body))
            if parsed.path == "/api/countries":
                return self._send_json({"countries": store.add_or_toggle_country(body)})
            if parsed.path == "/api/cache/clear":
                store.clear_cache()
                return self._send_json({"ok": True})
            if parsed.path == "/api/telegram/test":
                snap = store.snapshot()["settings"]
                tok = (body.get("telegramBotToken") or snap.get("telegramBotToken") or "").strip()
                cid = (body.get("telegramChatId") or snap.get("telegramChatId") or "").strip()
                ok, msg = send_telegram_message(
                    tok,
                    cid,
                    "✅ <b>تم ربط رادار الأسعار (PriceRadar UAE) بنجاح!</b>\n\nسيصلك تنبيه فوري هنا بمجرد انخفاض سعر أي منتج تتابعه تحت السعر المستهدف 🔔📉",
                )
                return self._send_json({"ok": ok, "message": msg})
            if parsed.path == "/api/inspect-url":
                country = store.get_country(body.get("country") or store.snapshot()["settings"]["defaultCountry"])
                o = inspect_candidate({"url": (body.get("url") or "").strip(), "title": ""}, country)
                if not o:
                    return self._send_json({"error": "لم نتمكن من قراءة السعر تلقائياً من هذا الرابط"})
                return self._send_json({"offer": o})
            if parsed.path == "/api/tracked":
                return self._send_json(store.add_tracked(body))
            if parsed.path == "/api/tracked/refresh":
                tid = body.get("id", "")
                if tid:
                    item, err = refresh_one(tid)
                    return self._send_json({"item": item, "error": err})
                refreshed = [refresh_one(it["id"])[0] for it in store.snapshot()["tracked"]]
                return self._send_json({"tracked": refreshed})
            if parsed.path == "/api/demo":
                tracked = store.seed_demo()
                country = store.get_country("AE")
                now = now_iso()
                demo_offers = [
                    {"id": "d0", "title": "Apple iPhone 16 Pro 256GB (Refurbished Grade A)", "price": 3499, "currency": "AED", "store": "Cartlow UAE", "domain": "cartlow.com", "url": "https://www.cartlow.com/uae/en", "image": "", "rating": 4.4, "source": "demo", "isRefurbished": True, "fetchedAt": now},
                    {"id": "d1", "title": "Apple iPhone 16 Pro 256GB Desert Titanium (UAE)", "price": 4149, "currency": "AED", "store": "Noon UAE", "domain": "noon.com", "url": "https://www.noon.com/uae-en/", "image": "", "rating": 4.8, "source": "demo", "fetchedAt": now},
                    {"id": "d2", "title": "Apple iPhone 16 Pro 256GB — Official UAE Warranty", "price": 4299, "currency": "AED", "store": "Amazon.ae", "domain": "amazon.ae", "url": "https://www.amazon.ae/", "image": "", "rating": 4.7, "source": "demo", "fetchedAt": now},
                    {"id": "d3", "title": "Apple iPhone 16 Pro 256GB 5G Smartphone", "price": 4499, "currency": "AED", "store": "Sharaf DG", "domain": "uae.sharafdg.com", "url": "https://uae.sharafdg.com/", "image": "", "rating": 4.6, "source": "demo", "fetchedAt": now},
                    {"id": "d4", "title": "iPhone 16 Pro 256GB Natural Titanium", "price": 4549, "currency": "AED", "store": "Jumbo Electronics", "domain": "jumbo.ae", "url": "https://www.jumbo.ae/", "image": "", "rating": 4.5, "source": "demo", "fetchedAt": now},
                    {"id": "d5", "title": "Apple iPhone 16 Pro 256GB Middle East Version", "price": 4599, "currency": "AED", "store": "Virgin Megastore", "domain": "virginmegastore.ae", "url": "https://www.virginmegastore.ae/", "image": "", "rating": 4.6, "source": "demo", "fetchedAt": now},
                    {"id": "d6", "title": "Apple iPhone 16 Pro 256GB Unlocked", "price": 4699, "currency": "AED", "store": "Carrefour UAE", "domain": "carrefouruae.com", "url": "https://www.carrefouruae.com/", "image": "", "rating": 4.4, "source": "demo", "fetchedAt": now},
                    {"id": "d7", "title": "MagSafe Clear Case Cover for iPhone 16 Pro", "price": 59, "currency": "AED", "store": "Amazon.ae", "domain": "amazon.ae", "url": "https://www.amazon.ae/", "image": "", "rating": 4.3, "source": "demo", "fetchedAt": now},
                ]
                an = analyze_offers("iPhone 16 Pro 256GB", demo_offers)
                with last_offers_lock:
                    last_offers = demo_offers
                return self._send_json({
                    "tracked": tracked,
                    "search": {"query": "iPhone 16 Pro 256GB", "country": country, "mode": "demo_preview", "fromCache": False, "offers": demo_offers, "analysis": an, "durationMs": 28, "searchedAt": now},
                })
            self.send_error(404)

        def do_PATCH(self):
            parsed = urllib.parse.urlparse(self.path)
            if parsed.path == "/api/tracked":
                body = self._read_json()
                updated = store.update_target(body.get("id"), body.get("targetPrice", 0))
                if not updated:
                    return self._send_json({"error": "not found"}, 404)
                return self._send_json(updated)
            self.send_error(404)

        def do_DELETE(self):
            parsed = urllib.parse.urlparse(self.path)
            if parsed.path == "/api/tracked":
                qs = urllib.parse.parse_qs(parsed.query)
                tid = (qs.get("id") or [""])[0]
                store.delete_tracked(tid)
                return self._send_json({"ok": True})
            self.send_error(404)

    httpd = ThreadingHTTPServer(("127.0.0.1", port), Handler)
    actual_port = httpd.server_address[1]
    url = f"http://127.0.0.1:{actual_port}/"
    print(f"PriceRadar UAE v2.0 (Python Edition) running at {url}")
    if open_browser:
        threading.Timer(0.3, lambda: launch_desktop_window(url)).start()
    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        httpd.server_close()


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--port", type=int, default=0)
    ap.add_argument("--no-browser", action="store_true")
    args = ap.parse_args()
    run_server(port=args.port, open_browser=not args.no_browser)
