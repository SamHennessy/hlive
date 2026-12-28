package page

import l "github.com/SamHennessy/hlive"

func HLiveKitCache() *l.Page {
	return hkPage("Cache", "Cache", "/hlivekit/cache",
		hkPageHeader("Cache", "Cache a page's SSR output so repeat requests skip rendering entirely."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				"HLive's ", l.T("code", l.Class("inline-code"), "Page"), " can be given anything that implements its small ",
				l.T("code", l.Class("inline-code"), "Cache"), " interface (", l.T("code", l.Class("inline-code"), "Get"), "/",
				l.T("code", l.Class("inline-code"), "Set"), "), and will use it to skip the SSR render pipeline for a request whose output "+
					"hasn't changed since it was last cached. hlivekit ships three adapters over popular in-memory cache libraries: ",
				l.T("code", l.Class("inline-code"), "CacheRistretto"), ", ", l.T("code", l.Class("inline-code"), "CacheOtter"), ", and ",
				l.T("code", l.Class("inline-code"), "CacheTheine"), " — pick whichever fits your app.",
			),
			l.T("p",
				"This only affects the initial HTTP/SSR render — the one that's a good candidate for a CDN in the first place, as covered in ",
				l.T("a", l.Attrs{"href": "/concepts#html-vs-websocket"}, "HTML vs WebSocket"), ". It has no effect on WebSocket renders, which "+
					"always run live since they reflect a specific session's current state.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p",
					l.T("strong", "Note: "), "the value cached is a page's serialized node tree, so its size varies per page. hlivekit's ",
					l.T("code", l.Class("inline-code"), "Ristretto"), " and ", l.T("code", l.Class("inline-code"), "Theine"), " adapters pass a "+
						"cost of ", l.T("code", l.Class("inline-code"), "0"), " for every ", l.T("code", l.Class("inline-code"), "Set"), " (matching "+
						"the ", l.T("code", l.Class("inline-code"), "Cache"), " interface, which has no room for a per-item cost), so out of the box "+
						"neither bounds memory by the actual byte size of what's cached — only by entry count. If that matters for your app, "+
						"either bound generously by count or fork the relevant adapter to compute a cost from ", l.T("code", l.Class("inline-code"), "len(value.([]byte))"),
					". Otter sidesteps this entirely: its size limit is configured once via ", l.T("code", l.Class("inline-code"), "Weigher"),
					", not passed on every write.",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewCacheRistretto(cache *ristretto.Cache[string, any]) *CacheRistretto"), " — wrap a Ristretto cache."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewCacheOtter(cache *otter.Cache[string, any]) *CacheOtter"), " — wrap an Otter cache."),
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewCacheTheine(cache *theine.Cache[string, any]) *CacheTheine"), " — wrap a Theine cache."),
				l.T("li", l.T("code", l.Class("inline-code"), "l.PageOptionCache(cache l.Cache) func(*l.Page)"), " — the ", l.T("code", l.Class("inline-code"), "l.NewPage"), " option that installs any of them."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"A high-traffic marketing or content page that's expensive to render but identical for most visitors — caching its SSR "+
					"output means the render pipeline only has to run again once the underlying content actually changes, not on every "+
					"request.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "ristretto"},
			l.T("h2", "Ristretto"),
			l.T("p",
				l.T("a", l.Attrs{"href": "https://github.com/dgraph-io/ristretto", "target": "_blank", "rel": "noopener noreferrer"}, "Ristretto"),
				" is the original adapter hlivekit shipped with, now updated to its generics-based ", l.T("code", l.Class("inline-code"), "v2"),
				" API. It uses a Sampled LFU eviction policy behind a TinyLFU admission filter, and bounds the cache by a configurable "+
					"cost total rather than a raw entry count.",
			),
			highlightBlock("go", `ristrettoCache, err := ristretto.NewCache(&ristretto.Config[string, any]{
	NumCounters: 1e7,
	MaxCost:     1 << 30,
	BufferItems: 64,
})
if err != nil {
	log.Fatal(err)
}

cache := hlivekit.NewCacheRistretto(ristrettoCache)

f := func() *l.Page {
	return l.NewPage(l.PageOptionCache(cache))
}

http.Handle("/", l.NewPageServer(f))`),

			l.T("h3", "Pros"),
			l.T("ul",
				l.T("li", "The most battle-tested of the three — it's been in wide production use for years, including inside Dgraph/Badger."),
				l.T("li", "Cost-based bounding fits a cache of variably-sized page trees well, once you wire up a real ", l.T("code", l.Class("inline-code"), "Cost"), " function."),
				l.T("li", "No extra dependency if your app already uses Ristretto elsewhere for a different cache."),
			),
			l.T("h3", "Cons"),
			l.T("ul",
				l.T("li", "Development has slowed and mostly tracks the needs of Dgraph/Badger rather than general-purpose caching."),
				l.T("li", "Under high write contention, ", l.T("code", l.Class("inline-code"), "Set"), " calls can be silently dropped rather than applied — tolerable here since a miss just costs an extra SSR render, but worth knowing."),
				l.T("li", "Config has some sharp edges — ", l.T("code", l.Class("inline-code"), "NumCounters"), "/", l.T("code", l.Class("inline-code"), "MaxCost"), "/", l.T("code", l.Class("inline-code"), "BufferItems"), " take some tuning to get right."),
				l.T("li", "No built-in proactive TTL sweep; expired entries are only cleaned up lazily via ", l.T("code", l.Class("inline-code"), "TtlTickerDurationInSec"), "."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "otter"},
			l.T("h2", "Otter"),
			l.T("p",
				l.T("a", l.Attrs{"href": "https://github.com/maypok86/otter", "target": "_blank", "rel": "noopener noreferrer"}, "Otter"),
				" v2 is a newer cache built around Adaptive W-TinyLFU — the same policy family used by Java's Caffeine. It configures its "+
					"size bound once, up front, rather than per write.",
			),
			highlightBlock("go", `otterCache, err := otter.New(&otter.Options[string, any]{
	MaximumWeight: 1 << 30,
	Weigher: func(key string, value any) uint32 {
		b, ok := value.([]byte)
		if !ok {
			return 1
		}

		return uint32(len(b))
	},
	ExpiryCalculator: otter.ExpiryWriting[string, any](time.Hour),
})
if err != nil {
	log.Fatal(err)
}

cache := hlivekit.NewCacheOtter(otterCache)

f := func() *l.Page {
	return l.NewPage(l.PageOptionCache(cache))
}

http.Handle("/", l.NewPageServer(f))`),

			l.T("h3", "Pros"),
			l.T("ul",
				l.T("li", "Adaptive W-TinyLFU tends to hold a higher hit rate across a wider range of workloads than Ristretto's fixed TinyLFU/Sampled LFU pairing."),
				l.T("li", "No dropped writes under contention — every ", l.T("code", l.Class("inline-code"), "Set"), " is actually applied."),
				l.T("li", "Weight-based sizing (the ", l.T("code", l.Class("inline-code"), "Weigher"), ") is configured once, so it naturally bounds by actual byte size — the caveat above doesn't apply if you set one."),
				l.T("li", "Built-in expiry calculators give you real, proactive TTLs without extra machinery."),
			),
			l.T("h3", "Cons"),
			l.T("ul",
				l.T("li", "Younger project with far less production mileage than Ristretto, despite strong published benchmarks."),
				l.T("li", "Larger, more Caffeine-shaped API surface (loaders, refresh, bulk operations) than this simple ", l.T("code", l.Class("inline-code"), "Get"), "/", l.T("code", l.Class("inline-code"), "Set"), " use case needs."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "theine"},
			l.T("h2", "Theine"),
			l.T("p",
				l.T("a", l.Attrs{"href": "https://github.com/Yiling-J/theine-go", "target": "_blank", "rel": "noopener noreferrer"}, "Theine"),
				" also implements Adaptive W-TinyLFU, with an API shaped almost exactly like Ristretto's — a cost-bounded ",
				l.T("code", l.Class("inline-code"), "Set"), " plus an explicit ", l.T("code", l.Class("inline-code"), "SetWithTTL"),
				" — which makes it close to a drop-in swap. It's the cache behind Vitess.",
			),
			highlightBlock("go", `theineCache, err := theine.NewBuilder[string, any](1 << 30).Build()
if err != nil {
	log.Fatal(err)
}

cache := hlivekit.NewCacheTheine(theineCache)

f := func() *l.Page {
	return l.NewPage(l.PageOptionCache(cache))
}

http.Handle("/", l.NewPageServer(f))`),

			l.T("h3", "Pros"),
			l.T("ul",
				l.T("li", "Adaptive W-TinyLFU hit rates, with an API close enough to Ristretto's that migrating an existing adapter is a small diff."),
				l.T("li", "Proven in production as Vitess's cache, at a scale that exercises real workloads."),
				l.T("li", "A proactive, hierarchical timer-wheel TTL implementation — good fit if SSR entries should expire promptly rather than just get evicted under memory pressure."),
			),
			l.T("h3", "Cons"),
			l.T("ul",
				l.T("li", "Same per-call cost caveat as Ristretto applies unless you compute a real cost from the cached value."),
				l.T("li", "Smaller community and ecosystem than Ristretto's."),
				l.T("li", "Its sharded-map design scales somewhat worse than Otter's across very high core counts."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "which-one"},
			l.T("h2", "Which one should you use?"),
			l.T("p",
				"For a new project, reach for ", l.T("strong", "Otter"), " or ", l.T("strong", "Theine"), " over Ristretto — both implement a "+
					"newer eviction policy with better hit rates and no dropped writes, and either one's TTL support is a real win for SSR "+
					"cache entries, which are dead weight within minutes of the page's WebSocket connecting. Pick ", l.T("strong", "Ristretto"),
				" instead only if your app already depends on it for another cache and you'd rather not add a second cache dependency.",
			),
		),
	)
}
