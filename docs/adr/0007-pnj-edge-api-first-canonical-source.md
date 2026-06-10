# PNJ edge API as first canonical source

Use PNJ's public edge API as the first Canonical Source because the implementation spike found that it returns reachable JSON for Ho Chi Minh City gold prices, including SJC gold bar and 9999 gold ring rows. The adapter normalizes PNJ's displayed `1,000 VND/chi` values into integer VND per tael for storage and comparison.
