# Davis Vantage Vue packets

This Vue sends one packet every 2.5625 s. In `rtldavis.log`, 497,169 complete
cycles followed this sequence (hex). Types `E`, `5` and `8` recur every 10.25 s.
The others recur every 51.25 s.

```text
E 5 8 A   E 5 8 2   E 5 8 7   E 5 8 3   E 5 8 9
```

## Shared fields

Index the logged `raw_message` from zero. Widen bytes before shifting and use
floating-point division.

- `b[0]` contains type (bits 7–4), low battery (bit 3) and transmitter ID (bits 2–0).
- `b[1]` gives current mph. To break ties, compare `b[5] & 15` (`b[4] >> 4` for type `9`). Fractional scale unknown.
- Estimated direction in degrees = `(2*b[2] + ((b[4] >> 1) & 1)) * (360.0/512)`. Bit 0 of `b[4]` is unexplained.
- `b[6..7]` holds the big-endian CRC-16 of bytes 0–5 (polynomial `0x1021`, initial value 0, no reflection or final XOR).

## Payloads

The 10-bit fields use two layouts.

```text
P = (b[3] << 2) + (b[4] >> 6)
N = b[3] + ((b[4] & 0x30) << 4)
```

| Type | Example from the log | Interpretation |
|---|---|---|
| `2` | `20 00 de d4 c1 85 62 4d` | Supercapacitor, `P` = 851 counts. Recharges in daylight. |
| `3` | `30 00 ec fd 01 89 76 c7` | Probable backup battery reading, `P` = 1012 counts. |
| `5` | `50 06 23 ff 51 0c 22 e2` | Rain timer, `N` = 511 seconds. |
| `7` | `70 00 f2 c2 c1 8f 3a 2c` | Solar panel output, `P` = 779 counts. Median 5 at midnight, 776 at noon. |
| `8` | `80 01 07 20 e9 05 53 15` | Outside temperature, `((b[3] << 4) + (b[4] >> 4)) / 10` = 52.6 °F. Sign unverified below 0 °F. |
| `9` | `90 00 ec 04 61 30 d7 f4` | Peak gust, 4 mph, 3 intervals ago, direction sector 0. |
| `A` | `a0 00 e6 82 2b 00 cd 7d` | Relative humidity, `N / 10` = 64.2%. |
| `E` | `e0 00 ec 1f 01 0e fd 4d` | Rain tips, `b[3] & 0x7F` = 31. Wraps 127 → 0. Delta = `(new - old + 128) % 128`. |

**Power.** Type `3` reports `P` as `backup_battery.raw_counts` and estimates
`backup_battery.voltage` as `P / 300.0` volts. This provisionally uses the
same scale as the supercapacitor (type `2`) and solar panel (type `7`).
Each packet's low-battery warning comes directly from header bit 3.

| Previous JSON field | Current JSON field | Meaning |
|---|---|---|
| `battery.voltage` | `supercapacitor.voltage` | Supercapacitor voltage |
| `battery.is_low` | `supercapacitor.backup_battery_low` | Backup battery warning at the time of the type `2` reading |
| — | `backup_battery.voltage` | Estimated backup battery voltage |
| — | `backup_battery.raw_counts` | Original 10-bit reading |
| — | `backup_battery.is_low` | Backup battery warning at the time of the type `3` reading |

Both type `3` packets in `sample-log.txt` pass CRC and are 51.25 s apart.
At 19:11:28 bytes 3–4 were `fd 03` and at 19:12:19 they were `fd 01`.
Both give 1,012 counts (about 3.373 V) while the surrounding type `2` readings
fell from 744 to 742. In the longer log, all 59 isolated type `3` dips of ≥10
counts coincided with near-minimum supercapacitor readings (308–309).

The [WeatherLink sensor catalog](https://weatherlink.github.io/v2-api/interactive-sensor-catalog)
lists separate battery, supercapacitor and solar panel voltages for the Vue
(sensor 37, record 23). It gives no radio packet mapping. The
[WeeWX driver](https://github.com/lheijst/weewx-rtldavis/blob/master/bin/user/rtldavis.py#L1021-L1042)
leaves type `3` unidentified, so the battery interpretation remains provisional.
The voltage scale still needs verification against a measured battery voltage.
An [independent Vue capture](https://github.com/ypodim/davis-vue-rfm95/blob/main/logs/afc-first-contact.log)
reports bytes 3–4 as `ff c3` for type `3`. We report all 1,023 counts
(`0x3ff`, estimated 3.41 V), though this code may indicate a missing reading.

**Rain.** Only `N == 1023` means no rain (`50 00 ec ff 71 0c 8e cb`).
If `b[4] & 0x40` is set, seconds = `N`. Otherwise seconds = `N / 16`
(`50 08 25 cc 13 02 dc 46` gives 28.75 s). The timer holds the last tip
interval, then grows as the wait exceeds it. Rate = `3600 × depth per tip / seconds`.

**Gust.** `b[3]` matched the maximum whole mph over the latest 200 packets
(including this one, 512.5 s of samples) in 271,193 of 271,194 complete windows.
`b[5] >> 4` counts 20-packet intervals back from 0 to 9. `b[5] & 15` matched
the peak packet's `b[2] >> 4` in 88,934 of 88,935 windows with a unique peak.

Cross-checked against the [DavisRFM69 protocol notes](https://github.com/dekay/DavisRFM69/wiki/Message-Protocol)
and [WeeWX Meteostick decoder](https://github.com/matthewwall/weewx-meteostick/blob/master/bin/user/meteostick.py).
