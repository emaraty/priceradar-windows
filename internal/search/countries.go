package search

type CountryConfig struct {
	Code           string   `json:"code"`
	NameAr         string   `json:"nameAr"`
	NameEn         string   `json:"nameEn"`
	Flag           string   `json:"flag"`
	Currency       string   `json:"currency"`
	CurrencySymbol string   `json:"currencySymbol"`
	USDToLocal     float64  `json:"usdToLocal"`
	Enabled        bool     `json:"enabled"`
	QuerySuffixEn  string   `json:"querySuffixEn"`
	QuerySuffixAr  string   `json:"querySuffixAr"`
	MarketLocale   string   `json:"marketLocale"`
	CurrencyTokens []string `json:"currencyTokens"`
}

func DefaultCountries() []CountryConfig {
	return []CountryConfig{
		{
			Code:           "AE",
			NameAr:         "الإمارات",
			NameEn:         "United Arab Emirates",
			Flag:           "🇦🇪",
			Currency:       "AED",
			CurrencySymbol: "د.إ",
			USDToLocal:     3.6725,
			Enabled:        true,
			QuerySuffixEn:  "price UAE AED",
			QuerySuffixAr:  "سعر الامارات درهم",
			MarketLocale:   "en-AE",
			CurrencyTokens: []string{"AED", "DHS", "DH", "د.إ", "درهم"},
		},
		{
			Code:           "SA",
			NameAr:         "السعودية",
			NameEn:         "Saudi Arabia",
			Flag:           "🇸🇦",
			Currency:       "SAR",
			CurrencySymbol: "ر.س",
			USDToLocal:     3.75,
			Enabled:        false,
			QuerySuffixEn:  "price Saudi Arabia SAR",
			QuerySuffixAr:  "سعر السعودية ريال",
			MarketLocale:   "en-SA",
			CurrencyTokens: []string{"SAR", "SR", "ر.س", "ريال"},
		},
		{
			Code:           "KW",
			NameAr:         "الكويت",
			NameEn:         "Kuwait",
			Flag:           "🇰🇼",
			Currency:       "KWD",
			CurrencySymbol: "د.ك",
			USDToLocal:     0.307,
			Enabled:        false,
			QuerySuffixEn:  "price Kuwait KWD",
			QuerySuffixAr:  "سعر الكويت دينار",
			MarketLocale:   "en-KW",
			CurrencyTokens: []string{"KWD", "KD", "د.ك"},
		},
		{
			Code:           "QA",
			NameAr:         "قطر",
			NameEn:         "Qatar",
			Flag:           "🇶🇦",
			Currency:       "QAR",
			CurrencySymbol: "ر.ق",
			USDToLocal:     3.64,
			Enabled:        false,
			QuerySuffixEn:  "price Qatar QAR",
			QuerySuffixAr:  "سعر قطر ريال",
			MarketLocale:   "en-QA",
			CurrencyTokens: []string{"QAR", "QR", "ر.ق"},
		},
		{
			Code:           "BH",
			NameAr:         "البحرين",
			NameEn:         "Bahrain",
			Flag:           "🇧🇭",
			Currency:       "BHD",
			CurrencySymbol: "د.ب",
			USDToLocal:     0.376,
			Enabled:        false,
			QuerySuffixEn:  "price Bahrain BHD",
			QuerySuffixAr:  "سعر البحرين دينار",
			MarketLocale:   "en-BH",
			CurrencyTokens: []string{"BHD", "BD", "د.ب"},
		},
		{
			Code:           "OM",
			NameAr:         "عُمان",
			NameEn:         "Oman",
			Flag:           "🇴🇲",
			Currency:       "OMR",
			CurrencySymbol: "ر.ع",
			USDToLocal:     0.385,
			Enabled:        false,
			QuerySuffixEn:  "price Oman OMR",
			QuerySuffixAr:  "سعر عمان ريال",
			MarketLocale:   "en-OM",
			CurrencyTokens: []string{"OMR", "RO", "ر.ع"},
		},
		{
			Code:           "EG",
			NameAr:         "مصر",
			NameEn:         "Egypt",
			Flag:           "🇪🇬",
			Currency:       "EGP",
			CurrencySymbol: "ج.م",
			USDToLocal:     49.5,
			Enabled:        false,
			QuerySuffixEn:  "price Egypt EGP",
			QuerySuffixAr:  "سعر مصر جنيه",
			MarketLocale:   "en-EG",
			CurrencyTokens: []string{"EGP", "LE", "ج.م", "جنيه"},
		},
		{
			Code:           "US",
			NameAr:         "أمريكا (عالمي)",
			NameEn:         "United States (Global)",
			Flag:           "🇺🇸",
			Currency:       "USD",
			CurrencySymbol: "$",
			USDToLocal:     1.0,
			Enabled:        false,
			QuerySuffixEn:  "price buy USD",
			QuerySuffixAr:  "price buy USD",
			MarketLocale:   "en-US",
			CurrencyTokens: []string{"USD", "$"},
		},
	}
}
