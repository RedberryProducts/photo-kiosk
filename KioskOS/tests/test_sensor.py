import http.client
import json
import sys
import threading
import time
import unittest
from pathlib import Path
from unittest.mock import call, mock_open, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "usr/local/bin"))
import kiosk_sensor as sensor


class SensorTests(unittest.TestCase):
    def test_adc_protocol(self):
        device = mock_open()
        device.return_value.write.side_effect = len
        device.return_value.read.side_effect = [b"\xff\xfe", b"\x01"]
        with patch("builtins.open", device), patch.object(sensor.fcntl, "ioctl") as ioctl:
            self.assertEqual(sensor.read_adc(), -2)
            device.assert_called_once_with("/dev/i2c-1", "r+b", buffering=0)
            ioctl.assert_called_once_with(device.return_value, 0x0703, 0x49)
            self.assertEqual(device.return_value.write.call_args_list,
                             [call(b"\x01\xc3\x83"), call(b"\x00")])
            with self.assertRaises(OSError):
                sensor.read_adc()

    def setUp(self):
        self.server = sensor.SensorServer(("127.0.0.1", 0), sensor.Handler)
        self.addCleanup(self.server.server_close)
        thread = threading.Thread(target=self.server.serve_forever, args=(0.02,))
        thread.start()
        self.addCleanup(thread.join)
        self.addCleanup(self.server.shutdown)

    def get(self, status):
        client = http.client.HTTPConnection(*self.server.server_address, timeout=1)
        try:
            client.request("GET", "/", headers={"Origin": "http://127.0.0.1:8080"})
            response = client.getresponse()
            self.assertEqual(response.status, status)
            self.assertEqual(response.getheader("Cache-Control"), "no-store")
            self.assertEqual(response.getheader("Access-Control-Allow-Origin"), "*")
            self.assertEqual(response.getheader("Content-Type"), "application/json")
            return json.loads(response.read())
        finally:
            client.close()

    def test_booth_requests_share_one_sample_without_logging(self):
        with patch.object(sensor, "sample", return_value=412) as sample:
            self.server.poll()
            with patch("sys.stderr") as log:
                for _ in range(4):
                    self.assertEqual(self.get(200), {"raw": 412, "adc_voltage": 0.0515, "fc22_voltage": 0.103})
                log.write.assert_not_called()
            sample.assert_called_once_with()

    def test_reconnect(self):
        attempts = [FileNotFoundError(), 12345, OSError(), 0]
        with patch.object(sensor, "sample", side_effect=attempts):
            self.server.poll()
            self.get(503)
            self.server.poll()
            self.assertEqual(self.get(200), {
                "raw": 12345, "adc_voltage": 1.543125, "fc22_voltage": 3.08625,
            })
            self.server.poll()
            self.assertEqual(self.get(503), {"error": "sensor unavailable"})
            self.server.poll()
            self.assertEqual(self.get(200)["raw"], 0)

    def test_stalled_reader(self):
        self.server.latest = (time.monotonic() - sensor.MAX_AGE, {"raw": 1})
        with patch.object(sensor, "__file__", str(Path(__file__).resolve())):
            reader = threading.Thread(target=self.server.poll)
            reader.start()
            self.get(503)
            reader.join(2)
            self.assertFalse(reader.is_alive())
            self.assertIsNone(self.server.latest)
        with patch.object(sensor, "sample", return_value=8000):
            self.server.poll()
            self.assertEqual(self.get(200)["fc22_voltage"], 2)


if __name__ == "__main__":
    if "--read" in sys.argv:
        time.sleep(5)
    else:
        unittest.main()
