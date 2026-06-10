# Official SJC as optional source

Add the official SJC XML endpoint as an optional source selected with `CANONICAL_SOURCE=sjc_official`, but keep PNJ as the default Canonical Source. The source spike found historical documentation for `https://sjc.com.vn/xml/tygiavang.xml`, but live requests from this environment currently receive Cloudflare challenges, so SJC should be treated as a candidate source until it is proven reachable from the deployment host.
