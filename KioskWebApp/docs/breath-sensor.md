# Breath sensor

A guest blows into the alcohol sensor and the booth starts a run with their band. The sensor has its own program on the Pi. The booth page reads it directly, without the kiosk's Go app or the server.

## What the sensor program must do

- Answer `GET http://127.0.0.1:8081/` with the latest reading as JSON (`{"raw":412,"adc_voltage":0.0515,"fc22_voltage":0.103}`). The booth uses only `raw`. Without a fresh reading it answers 503.
- Send the header `Access-Control-Allow-Origin: *`. The booth page is on port 8080, so the browser blocks the answer without it.
- The booth connects over loopback. The service also accepts LAN requests on port 8081.
- Answer within 1 second. Read the sensor in the background and return the latest value, not a new measurement per request.
- Don't log each request: the booth sends about 345,000 a day, and `/tmp` on the Pi is memory.

## How the booth reads it

`resources/js/kiosk/breath.ts` holds the address, the timings and the bands.

1. It reads 4 times a second, one request at a time.
2. The median of the last 3 seconds is the resting level. On the kiosk it was about 550 in calm air, and it drifts with heat and the alcohol in the room.
3. A reading 400 or more above the resting level starts a blow. When the resting level is over 800, as it is right after a blow, the reading must rise by half that level instead. The booth keeps reading for 1.5 seconds and takes the highest value.
4. The rise from the resting level to that value picks the band, and the run starts.
5. Blows during a run are ignored. After a run the booth needs 3 seconds to learn the resting level again.

| Rise above the resting level | Band |
|---|---|
| 0–399 | None |
| 400–1199 | Low |
| 1200–2999 | Medium |
| 3000–5999 | High |
| 6000 and up | Very high |

A sober blow that raises the reading by less than 400 looks like calm air, so it starts nothing. That guest taps the screen.

After 4 failed reads in a row the booth shows "TAP TO START" and tries again every 5 seconds. A tap starts a run without a band, whether or not the sensor works. It has no blow to answer, so it skips the sensor line and "My turn." and opens on "Eeny,". The AI roast then has about 4 seconds to arrive instead of 7; after that the booth uses a ready-made one.

`?sensor=off` turns the sensor off and `?sensor=demo` keeps the blow screen without reading it.
