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
2. The median of the last 3 seconds is the resting level. On the kiosk it was between 550 and 990 with nobody blowing, and it drifts with heat and the alcohol in the room.
3. A sudden move away from the resting level starts a blow. The move must be at least 8% of the resting level and 1.5 times the spread of the last 3 seconds, so slow drift and a settling sensor start nothing.
4. The booth keeps reading for 1.5 seconds and takes the highest value. The rise from the resting level to that value picks the band, and the run starts.
5. Blows during a run are ignored. After a run the booth needs 3 seconds to learn the resting level again.

| Rise above the resting level | Band |
|---|---|
| Less than 8%, or a drop | None |
| 8% of the level, up to 749 | Low |
| 750–2499 | Medium |
| 2500–7999 | High |
| 8000 and up | Very high |

Medium and High are estimates. Nobody has recorded such a blow on the kiosk yet, so their limits divide the range between "a little" (about 400) and "a lot" (about 14500) in equal ratios. Change `BAND_FLOORS` once there are readings from more guests.

Sober breath lowers the reading. Blows recorded on the kiosk:

| Guest | Before | During the blow |
|---|---|---|
| Sober | 735 | 610 |
| Sober | 730 | 481 |
| Had a little | 730 | 1128 |
| Had a little | 985 | 1260 |
| Had a lot | 555 | 16448 |

After 4 failed reads in a row the booth shows "TAP TO START" and tries again every 5 seconds. A tap starts a run without a band, whether or not the sensor works. It has no blow to answer, so it skips the sensor line and "My turn." and opens on "Eeny,". The AI roast is written before the guest starts (`kiosk/roastWriter.ts`), so a tapped run gets it too. If it isn't ready, the ball keeps swinging and the booth repeats "Eeny, meeny, miney" for about 6 seconds, then shows a ready-made one.

`?sensor=off` turns the sensor off and `?sensor=demo` keeps the blow screen without reading it.
