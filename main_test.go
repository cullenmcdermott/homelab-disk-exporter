package main

import (
	"math"
	"testing"
)

// Values from the homelab's own drives, 2026-12-06.
func TestParseSATASMART(t *testing.T) {
	nan := math.NaN()
	for _, c := range []struct {
		name, json                                string
		used, written, temp, media, passed, spare float64
	}{
		{"Crucial MX500", `{"model_name":"CT1000MX500SSD1","smart_status":{"passed":true},"temperature":{"current":58},"ata_smart_attributes":{"table":[
			{"id":187,"value":100,"raw":{"value":0}},{"id":202,"value":46,"raw":{"value":54}},{"id":246,"value":100,"raw":{"value":1000}}]}}`,
			54, 512000, 58, 0, 1, nan},
		{"Samsung 870", `{"model_name":"Samsung SSD 870 EVO 1TB","smart_status":{"passed":false},"temperature":{"current":55},"ata_smart_attributes":{"table":[
			{"id":177,"value":92,"raw":{"value":143}},{"id":187,"value":100,"raw":{"value":3}}]}}`,
			8, nan, 55, 3, 0, nan},
		{"128GB SSD counts GiB", `{"model_name":"128GB SSD","smart_status":{"passed":true},"temperature":{"current":37},"ata_smart_attributes":{"table":[
			{"id":241,"value":100,"raw":{"value":38436}}]}}`,
			nan, 38436 * (1 << 30), 37, nan, 1, nan},
		{"USB bridge without SMART", `{"model_name":"Sabrent SB-2130-256"}`, nan, nan, nan, nan, nan, nan},
	} {
		var d diskInfo
		if err := parseSATASMART(&d, []byte(c.json)); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		for _, f := range []struct {
			field     string
			got, want float64
		}{
			{"used", d.PercentageUsed, c.used}, {"written", d.DataWrittenBytes, c.written}, {"temp", d.Temperature, c.temp},
			{"media errors", d.MediaErrors, c.media}, {"passed", d.SmartPassed, c.passed}, {"spare", d.AvailableSpare, c.spare},
		} {
			if f.got != f.want && (!math.IsNaN(f.got) || !math.IsNaN(f.want)) {
				t.Errorf("%s: %s = %v, want %v", c.name, f.field, f.got, f.want)
			}
		}
	}
}
