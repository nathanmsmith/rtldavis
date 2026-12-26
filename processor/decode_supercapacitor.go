package processor

import (
	"errors"
	"log/slog"

	"github.com/nathanmsmith/rtldavis/protocol"
)

// DecodeSupercapacitor returns the voltage of the sensor suite's supercapacitor in volts.
func DecodeSupercapacitor(m protocol.Message) (float32, error) {
	// Dario's calculation. Source:
	// https://www.carluccio.de/davis-vue-hacking-part-2/
	// Goldcap [v]= ((Byte3 * 4) + ((Byte4 && 0xC0) / 64)) / 100
	//
	// Dekay defers to Dario here.
	// https://github.com/dekay/DavisRFM69/wiki/Message-Protocol
	//
	// Luc, Kobuki, and Matthew Wall all divide by 300 instead of 100.
	// https://github.com/lheijst/weewx-rtldavis/blob/master/bin/user/rtldavis.py#L1098
	// https://github.com/matthewwall/weewx-meteostick/blob/master/bin/user/meteostick.py#L774-L776
	// https://github.com/kobuki/VPTools/blob/61e39ac9c561d439939bd8bbe1b9e77b72b7be27/Examples/ISSRx/ISSRx.ino#L174
	// https://github.com/kobuki/VPTools/issues/13
	//
	// The supercapacitor reaches about 3 V.
	// https://support.davisinstruments.com/article/0ics9tab6w-manual-vantage-vue-integrated-sensor-suite-manual-6250-6357
	//
	slog.Info("Supercapacitor reading received", "raw_byte_data", bytesToSpacedHex(m.Data))
	if GetMessageType(m) != 0x02 {
		return -1, errors.New("message does not have a supercapacitor reading")
	}

	// In sample-log.txt, 20 02 9b ba 01 8d e3 21 encodes 744 counts (2.48 V).
	raw := uint16(m.Data[3])<<2 | uint16(m.Data[4]>>6)
	if raw == 0x3FF {
		return -1, errors.New("no sensor")
	}

	return float32(raw) / 300.0, nil
}
