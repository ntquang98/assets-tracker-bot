# Assets Tracker

Assets Tracker is a personal asset monitoring assistant that watches configured market prices and reports notable changes to its owner through Telegram.

## Language

**Owner**:
The single person who configures assets, receives alerts, and asks the bot for reports.
_Avoid_: User, customer, account

**Asset**:
A tracked thing with a market price, such as Vietnam gold or Bitcoin.
_Avoid_: Product, ticker

**Vietnam Gold**:
The first supported asset, limited to domestic Vietnamese gold prices rather than global spot gold.
_Avoid_: Gold, XAU, BTC

**Gold Product**:
A domestic Vietnamese retail gold category whose price is tracked as its own series.
_Avoid_: Gold type, variant

**SJC Gold Bar**:
A Vietnam Gold product representing SJC-branded gold bar prices.
_Avoid_: SJC, bar

**9999 Gold Ring**:
A Vietnam Gold product representing 9999 gold ring prices.
_Avoid_: Ring gold, jewelry gold

**Price Quote**:
A timestamped buy price and sell price for one Gold Product from one price source.
_Avoid_: Price, rate

**Quote Unit**:
The normalized internal unit for Price Quotes: integer VND per tael.
_Avoid_: Display unit, source unit

**Price Source**:
A website or API that publishes Vietnam Gold quotes and can be parsed reliably.
_Avoid_: Provider, feed, exchange

**Canonical Source**:
The Price Source selected after testing candidate sources for availability, parse stability, and quote coverage.
_Avoid_: Official source, default provider

**Source Failure**:
A failed attempt to fetch or parse a Price Quote from a Price Source.
_Avoid_: Error, outage

**Source Health Alert**:
A Telegram notification sent after repeated Source Failures for the active Canonical Source.
_Avoid_: Error alert, failure notification

**Startup Status**:
A concise Telegram message sent when the bot process starts and confirms its configuration and storage health.
_Avoid_: Startup notification, deploy message

**Candidate Source**:
A Price Source considered for future use but not yet selected as the Canonical Source.
_Avoid_: Added source, custom source

**Official SJC Source**:
The optional Price Source that reads SJC's historical XML price feed when it is reachable from the runtime environment.
_Avoid_: SJC source

**WebGia SJC Source**:
The optional Price Source that reads WebGia's SJC page for Ho Chi Minh City SJC gold bar and SJC 9999 ring quotes.
_Avoid_: Official SJC source

**Decision Price**:
The sell side of a Price Quote, used by default for buy-timing alerts and analysis.
_Avoid_: Current price, market price

**Watch**:
An owner-defined instruction to observe one asset from one price source.
_Avoid_: Subscription, job, monitor

**Watcher Mode**:
The owner-controlled global state that determines whether scheduled Watches are active.
_Avoid_: On/off, enabled flag

**Quiet Mode**:
The Watcher Mode state where polling and storage continue but proactive Telegram messages are suppressed.
_Avoid_: Disabled, stopped

**Polling Cadence**:
The configured Vietnam-local times when the system checks each active Watch for a new Price Quote.
_Avoid_: Realtime, live, streaming

**Polling Run**:
A wall-clock-aligned check of all MVP Watches at one configured Polling Cadence time in Asia/Ho_Chi_Minh.
_Avoid_: Tick, interval run

**Startup Fetch**:
An immediate Polling Run attempted when the bot process starts.
_Avoid_: Warmup, initial tick

**Movement Alert**:
A Telegram notification sent when a Decision Price changes by at least the configured threshold.
_Avoid_: Notification, alarm

**Alert Batch**:
One Telegram message that groups all Movement Alerts detected during the same polling run.
_Avoid_: Batch, bundle

**Spread**:
The difference between a Price Quote's sell price and buy price.
_Avoid_: Difference, margin

**Alert Threshold**:
The owner-configurable minimum Decision Price change required to send a Movement Alert.
_Avoid_: Limit, trigger amount

**Alert Baseline**:
The most recent Price Quote used as the comparison point for deciding whether a new Movement Alert should fire.
_Avoid_: Previous price, last price

**Daily Summary**:
A scheduled Telegram message that summarizes the latest Vietnam Gold quotes and notable daily movement.
_Avoid_: Report, digest

**Chart Report**:
A V2 Telegram response that visualizes historical Price Quotes for one or more Gold Products.
_Avoid_: Report, summary

**Summary Time**:
The final configured Polling Cadence time of the Vietnam calendar day, after which the Daily Summary is sent to the Owner.
_Avoid_: Schedule, cron time

**Buy Signal**:
A Telegram notification that identifies a simple rebound pattern after a recent decline in the Decision Price.
_Avoid_: Recommendation, prediction, investment advice

**Signal Record**:
A stored record that a Buy Signal was already sent for one Gold Product on one Vietnam calendar day.
_Avoid_: Signal log, notification history

**Daily Close**:
The final stored Decision Price for a Gold Product on a Vietnam calendar day.
_Avoid_: Close price, end price

**Rebound Rule**:
The MVP Buy Signal rule requiring yesterday's Daily Close to be lower than the prior day and today's Daily Close to rebound by at least the Alert Threshold.
_Avoid_: Strategy, algorithm

**Signal History**:
The minimum set of Daily Closes required before the Rebound Rule can be evaluated.
_Avoid_: Lookback, sample size

**Bot Command**:
A Telegram command the Owner uses to inspect or change the personal tracker.
_Avoid_: API, endpoint, action

## Relationships

- The **Owner** owns every **Watch**
- A **Watch** observes exactly one **Asset**
- MVP starts with fixed Watches for **SJC Gold Bar** and **9999 Gold Ring**
- **Watcher Mode** applies globally to all day-one Watches
- **Quiet Mode** keeps collecting Price Quotes
- **Quiet Mode** suppresses Movement Alerts, Buy Signals, Daily Summaries, and Source Health Alerts
- **Quiet Mode** does not suppress Startup Status
- An active **Watch** uses the configured **Polling Cadence** through Polling Runs
- A **Startup Fetch** runs before the next wall-clock-aligned Polling Run
- A **Startup Fetch** stores Price Quotes but does not send Movement Alerts or Buy Signals
- **Vietnam Gold** is the only day-one **Asset**
- **Vietnam Gold** includes two day-one **Gold Products**: **SJC Gold Bar** and **9999 Gold Ring**
- Each **Gold Product** has its own price series
- A **Price Quote** records both buy and sell prices when the source provides both
- A **Price Quote** is stored using the **Quote Unit**
- A **Price Quote** comes from exactly one **Price Source**
- The **Canonical Source** is chosen only after testing candidate Price Sources
- **Candidate Sources** are added in code, not from Telegram commands in MVP
- **Official SJC Source** is a code-supported Candidate Source, not the default Canonical Source
- **WebGia SJC Source** is a code-supported Candidate Source that can be selected as the Canonical Source
- A **Source Failure** is stored for source health tracking
- A **Source Health Alert** is sent after three consecutive Source Failures
- **Startup Status** is sent when the bot process starts
- The **Decision Price** defaults to the sell price because it represents the owner's purchase cost
- A **Movement Alert** is based on the Decision Price crossing the configured **Alert Threshold**
- A **Movement Alert** compares the current Decision Price against the **Alert Baseline**, not merely the immediately previous Price Quote
- The first successful Price Quote for a Gold Product initializes its **Alert Baseline** silently
- After a Movement Alert fires, the triggering Price Quote becomes the new **Alert Baseline**
- Movement Alerts from the same polling run are sent as one **Alert Batch**
- A **Movement Alert** includes buy price, sell price, and **Spread**, while emphasizing the Decision Price movement
- The default **Alert Threshold** is 50,000 VND per tael
- A **Daily Summary** is sent even when no Movement Alert fires
- The **Summary Time** is the final configured Polling Cadence time
- A **Buy Signal** uses Daily Closes, not every hourly Price Quote
- A **Buy Signal** requires at least three Daily Closes of **Signal History**
- A **Buy Signal** fires when the **Rebound Rule** is satisfied
- A proactive **Buy Signal** is sent at most once per Gold Product per Vietnam calendar day using a **Signal Record**
- MVP **Bot Commands** are `/status`, `/watch_on`, `/watch_off`, `/threshold`, `/summary`, and `/signal`
- A **Chart Report** uses historical Price Quotes but is not part of MVP

## Example Dialogue

> **Dev:** "Can multiple users subscribe to the same **Watch**?"
> **Domain expert:** "No. There is only one **Owner**, and every **Watch** is personal to that owner."

## Flagged Ambiguities

- "user" is reserved for future product discussions. In the current scope, use **Owner** because the system is personal and single-user.
- "gold" is too vague for this project. In the current scope, use **Vietnam Gold** to mean domestic Vietnamese retail gold prices, not global spot gold.
- "both" means tracking **SJC Gold Bar** and **9999 Gold Ring** as separate price series, not averaging them into one Vietnam Gold price.
- "price" is too vague when buy and sell differ. Use **Price Quote** for the pair and **Decision Price** for the sell-side value used in buy-timing analysis.
- Source display units are normalized into the **Quote Unit** before comparison or storage.
- The first **Canonical Source** is not fixed by brand preference. It will be whichever tested **Price Source** is easiest to access, parse, and trust for both day-one Gold Products.
- **Official SJC Source** may be blocked by Cloudflare from some environments and must be tested from the deployment host before becoming the Canonical Source.
- **WebGia SJC Source** is SJC-priced page data from WebGia, not an official SJC endpoint.
- "realtime" means scheduled polling for this personal system, not streaming or minute-by-minute market data.
- **Polling Runs** align to configured wall-clock times in Asia/Ho_Chi_Minh.
- The default **Polling Cadence** is 09:05, 12:35, and 16:05 Asia/Ho_Chi_Minh.
- On process start, the bot attempts a **Startup Fetch** immediately, then resumes wall-clock-aligned Polling Runs.
- **Startup Fetch** is collection-only to avoid duplicate market alerts after deploys or restarts.
- "notification" is too broad. Use **Movement Alert** for threshold-triggered messages and **Daily Summary** for the scheduled daily heartbeat.
- A single **Source Failure** should not notify the Owner immediately.
- If both day-one Gold Products trigger Movement Alerts during one poll, the Owner receives one grouped **Alert Batch**.
- **Alert Baseline** allows cumulative smaller hourly changes to trigger one Movement Alert once they exceed the Alert Threshold.
- No Movement Alert is sent until a Gold Product has an existing Alert Baseline.
- Resetting the **Alert Baseline** after a Movement Alert prevents repeated alerts for the same price move.
- **Startup Status** should be concise and should not repeat on scheduler ticks.
- **Startup Status** is an operational health message, so it is sent even in **Quiet Mode**.
- The **Alert Threshold** is a bot-managed owner setting, not a hardcoded constant.
- Day-one bot controls use a global **Watcher Mode**. Per-product toggles are a later extension, not MVP behavior.
- `/watch_off` means **Quiet Mode**, not stopping polling or storage.
- Manual **Bot Commands** still respond in **Quiet Mode**.
- MVP Watches are initialized by the app, not created through Telegram commands.
- Adding arbitrary **Price Sources** from Telegram is explicitly out of MVP scope.
- A **Buy Signal** is pattern detection, not price prediction or investment advice.
- Buy-timing analysis uses **Daily Closes** even though collection happens hourly.
- Daily boundaries use the Vietnam calendar day.
- The MVP **Rebound Rule** is: day minus 2 Daily Close is greater than day minus 1 Daily Close, and today's Daily Close is at least one Alert Threshold above day minus 1 Daily Close.
- If fewer than three Daily Closes exist for a Gold Product, `/signal` reports that there is not enough history.
- Manual `/signal` may show the current Buy Signal state even when a **Signal Record** already exists.
- Chart report commands are not MVP **Bot Commands**.
- MVP Telegram messages are text-only; chart generation belongs to V2.
