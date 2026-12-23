# Breath sensor

A guest blows into the alcohol sensor and the booth starts a run with their band. The sensor has its own program on the Pi. The booth page reads it directly, without the kiosk's Go app or the server.

## What the sensor program must do

- Answer `GET http://127.0.0.1:8081/` with the latest reading as JSON: `{"raw": 412, ...}`. The booth uses only `raw`, the ADC value, and ignores the voltages. Without a fresh reading it answers 503.
- Send the header `Access-Control-Allow-Origin: *`. The booth page is on port 8080, so the browser blocks the answer without it.
- Listen on `127.0.0.1` only.
- Answer within 1 second. Read the sensor in the background and return the latest value, not a new measurement per request.
- Don't log each request: the booth sends about 345,000 a day, and `/tmp` on the Pi is memory.

## How the booth reads it

`resources/js/kiosk/breath.ts` holds the address, the timings and the bands.

1. It reads 4 times a second, one request at a time.
2. A reading of 400 or more starts a blow. The booth keeps reading for 1.5 seconds and takes the highest value.
3. That value picks the band, and the run starts.
4. The next blow counts only after the reading has dropped below 400. Blows during a run are ignored.

| Highest reading | Band |
|---|---|
| 0–399 | None |
| 400–1199 | Low |
| 1200–2999 | Medium |
| 3000–5999 | High |
| 6000 and up | Very high |

A sober blow stays below 400 and looks like calm air, so it starts nothing. That guest taps the screen.

After 4 failed reads in a row the booth shows "TAP TO START" and tries again every 5 seconds. A tap starts a run without a band, whether or not the sensor works. It has no blow to answer, so it skips the sensor line and "My turn." and opens on "Eeny,". The AI roast is written before the guest starts (`kiosk/roastWriter.ts`), so a tapped run gets it too. If it isn't ready, the ball keeps swinging and the booth repeats "Eeny, meeny, miney" for about 6 seconds, then shows a ready-made one.

`?sensor=off` turns the sensor off and `?sensor=demo` keeps the blow screen without reading it.
