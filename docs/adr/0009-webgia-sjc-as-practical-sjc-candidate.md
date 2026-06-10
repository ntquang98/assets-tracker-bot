# WebGia SJC as practical SJC candidate source

Add `webgia_sjc` as a selectable Candidate Source for SJC-priced Vietnam Gold quotes.

The official SJC XML adapter remains available as `sjc_official`, but live checks from this environment found the official endpoint blocked or unavailable. WebGia's SJC page is reachable and includes Ho Chi Minh City rows for both day-one Gold Products: SJC Gold Bar and 9999 Gold Ring.

PNJ remains the default Canonical Source. Owners who want SJC-priced page data can opt in with:

```text
CANONICAL_SOURCE=webgia_sjc
WEBGIA_SJC_URL=https://webgia.com/gia-vang/sjc/
```

WebGia publishes values as VND per chi. The adapter normalizes them to integer VND per tael before storage and alert evaluation.
