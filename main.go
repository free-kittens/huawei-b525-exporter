package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type SignalResponse struct {
	XMLName     xml.Name `xml:"response"`
	PCI         string   `xml:"pci"`
	SC          string   `xml:"sc"`
	CellID      string   `xml:"cell_id"`
	RSRQ        string   `xml:"rsrq"`
	RSRP        string   `xml:"rsrp"`
	RSSI        string   `xml:"rssi"`
	SINR        string   `xml:"sinr"`
	RSCP        string   `xml:"rscp"`
	ECIO        string   `xml:"ecio"`
	Mode        string   `xml:"mode"`
	ULBandwidth string   `xml:"ulbandwidth"`
	DLBandwidth string   `xml:"dlbandwidth"`
	TXPower     string   `xml:"txpower"`
	TDD         string   `xml:"tdd"`
	ULMCS       string   `xml:"ul_mcs"`
	DLMCS       string   `xml:"dl_mcs"`
	EARFCN      string   `xml:"earfcn"`
	RRCStatus   string   `xml:"rrc_status"`
	RAC         string   `xml:"rac"`
	LAC         string   `xml:"lac"`
	TAC         string   `xml:"tac"`
	Band        string   `xml:"band"`
	NEICellID   string   `xml:"nei_cellid"`
	PLMN        string   `xml:"plmn"`
	IMS         string   `xml:"ims"`
	WDLFreq     string   `xml:"wdlfreq"`
	LTEULFreq   string   `xml:"lteulfreq"`
	LTEDLFreq   string   `xml:"ltedlfreq"`
	Transmode   string   `xml:"transmode"`
	ENodeBID    string   `xml:"enodeb_id"`
	ARFCN       string   `xml:"arfcn"`
	BSIC        string   `xml:"bsic"`
	RXLev       string   `xml:"rxlev"`
}

type MonitoringResponse struct {
	XMLName             xml.Name `xml:"response"`
	CurrentConnectTime  string   `xml:"CurrentConnectTime"`
	CurrentUpload       string   `xml:"CurrentUpload"`
	CurrentDownload     string   `xml:"CurrentDownload"`
	CurrentDownloadRate string   `xml:"CurrentDownloadRate"`
	CurrentUploadRate   string   `xml:"CurrentUploadRate"`
	TotalUpload         string   `xml:"TotalUpload"`
	TotalDownload       string   `xml:"TotalDownload"`
	TotalConnectTime    string   `xml:"TotalConnectTime"`
	ShowTraffic         string   `xml:"showtraffic"`
}

type exporter struct {
	client      *http.Client
	routerURL   string
	signalDesc  *prometheus.Desc
	trafficDesc *prometheus.Desc
	infoDesc    *prometheus.Desc
	errorDesc   *prometheus.Desc
}

const namespace = "huawei_b525"
const routerDeviceSignalURL = "http://192.168.0.1/api/device/signal"
const routerMonitoringTrafficStatisticsURL = "http://192.168.0.1/api/monitoring/traffic-statistics"

var valueRegex = regexp.MustCompile(`[-+]?\d*\.?\d+`)

func newExporter(routerURL string, timeout time.Duration) *exporter {
	return &exporter{
		client:    &http.Client{Timeout: timeout},
		routerURL: strings.TrimRight(routerURL, "/"),
		signalDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "signal", "value"),
			"Signal metrics read from Huawei B525 /api/device/signal",
			[]string{"metric"},
			nil,
		),
		trafficDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "traffic", "value"),
			"Traffic metrics read from Huawei B525 /api/monitoring/traffic-statistics",
			[]string{"metric"},
			nil,
		),
		infoDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "router", "info"),
			"Constant metric with router metadata labels",
			[]string{"cell_id", "transmode", "enodeb_id", "band", "plmn"},
			nil,
		),
		errorDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "exporter", "scrape_error"),
			"1 when scrape against router fails, otherwise 0",
			nil,
			nil,
		),
	}
}

func (e *exporter) Describe(ch chan<- *prometheus.Desc) {
	ch <- e.signalDesc
	ch <- e.trafficDesc
	ch <- e.infoDesc
	ch <- e.errorDesc
}

func (e *exporter) Collect(ch chan<- prometheus.Metric) {
	err := e.collectSignal(ch)
	if trafficErr := e.collectTraffic(ch); trafficErr != nil && err == nil {
		err = trafficErr
	}

	scrapeError := 0.0
	if err != nil {
		scrapeError = 1
		log.Printf("router scrape failed: %v", err)
	}
	ch <- prometheus.MustNewConstMetric(e.errorDesc, prometheus.GaugeValue, scrapeError)
}

func (e *exporter) collectSignal(ch chan<- prometheus.Metric) error {
	body, err := e.fetch(routerDeviceSignalURL)
	if err != nil {
		return err
	}

	var data SignalResponse
	if err := xml.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("unmarshal signal response: %w", err)
	}

	emitSignalMetric(ch, e.signalDesc, "pci", parseFloat(data.PCI))
	emitSignalMetric(ch, e.signalDesc, "rsrq_db", parseUnitNumber(data.RSRQ))
	emitSignalMetric(ch, e.signalDesc, "rsrp_dbm", parseUnitNumber(data.RSRP))
	emitSignalMetric(ch, e.signalDesc, "rssi_dbm", parseUnitNumber(data.RSSI))
	emitSignalMetric(ch, e.signalDesc, "sinr_db", parseUnitNumber(data.SINR))
	emitSignalMetric(ch, e.signalDesc, "mode", parseFloat(data.Mode))
	emitSignalMetric(ch, e.signalDesc, "ul_bandwidth_mhz", parseUnitNumber(data.ULBandwidth))
	emitSignalMetric(ch, e.signalDesc, "dl_bandwidth_mhz", parseUnitNumber(data.DLBandwidth))
	emitSignalMetric(ch, e.signalDesc, "rrc_status", parseFloat(data.RRCStatus))
	emitSignalMetric(ch, e.signalDesc, "tac", parseFloat(data.TAC))
	emitSignalMetric(ch, e.signalDesc, "band", parseFloat(data.Band))
	emitSignalMetric(ch, e.signalDesc, "ims", parseFloat(data.IMS))
	emitSignalMetric(ch, e.signalDesc, "lte_ul_freq", parseFloat(data.LTEULFreq))
	emitSignalMetric(ch, e.signalDesc, "lte_dl_freq", parseFloat(data.LTEDLFreq))

	if dl, ul := parseEARFCN(data.EARFCN); dl != nil {
		emitSignalMetric(ch, e.signalDesc, "earfcn_dl", dl)
		emitSignalMetric(ch, e.signalDesc, "earfcn_ul", ul)
	}

	for name, value := range parseKeyedValues(data.TXPower) {
		emitSignalMetric(ch, e.signalDesc, "txpower_"+sanitizeLabel(name)+"_dbm", value)
	}
	for name, value := range parseKeyedValues(data.ULMCS) {
		emitSignalMetric(ch, e.signalDesc, "ul_mcs_"+sanitizeLabel(name), value)
	}
	for name, value := range parseKeyedValues(data.DLMCS) {
		emitSignalMetric(ch, e.signalDesc, "dl_mcs_"+sanitizeLabel(name), value)
	}

	ch <- prometheus.MustNewConstMetric(
		e.infoDesc,
		prometheus.GaugeValue,
		1,
		data.CellID,
		data.Transmode,
		data.ENodeBID,
		data.Band,
		data.PLMN,
	)

	return nil
}

func (e *exporter) collectTraffic(ch chan<- prometheus.Metric) error {
	body, err := e.fetch(routerMonitoringTrafficStatisticsURL)
	if err != nil {
		return err
	}

	var data MonitoringResponse
	if err := xml.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("unmarshal traffic response: %w", err)
	}

	emitTrafficMetric(ch, e.trafficDesc, "current_connect_time_seconds", parseFloat(data.CurrentConnectTime))
	emitTrafficMetric(ch, e.trafficDesc, "current_upload_bytes", parseFloat(data.CurrentUpload))
	emitTrafficMetric(ch, e.trafficDesc, "current_download_bytes", parseFloat(data.CurrentDownload))
	emitTrafficMetric(ch, e.trafficDesc, "current_download_rate_bytes_per_second", parseFloat(data.CurrentDownloadRate))
	emitTrafficMetric(ch, e.trafficDesc, "current_upload_rate_bytes_per_second", parseFloat(data.CurrentUploadRate))
	emitTrafficMetric(ch, e.trafficDesc, "total_upload_bytes", parseFloat(data.TotalUpload))
	emitTrafficMetric(ch, e.trafficDesc, "total_download_bytes", parseFloat(data.TotalDownload))
	emitTrafficMetric(ch, e.trafficDesc, "total_connect_time_seconds", parseFloat(data.TotalConnectTime))
	emitTrafficMetric(ch, e.trafficDesc, "show_traffic", parseFloat(data.ShowTraffic))

	return nil
}

func (e *exporter) fetch(path string) ([]byte, error) {
	url := path
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		url = e.routerURL + path
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request %s: %w", path, err)
	}
	req.Header.Set("Accept", "application/xml,text/xml,*/*")
	req.Header.Set("User-Agent", "huawei-b525-exporter/1.0")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("request %s returned status %d", path, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response %s: %w", path, err)
	}

	return body, nil
}

func emitSignalMetric(ch chan<- prometheus.Metric, desc *prometheus.Desc, name string, value *float64) {
	if value == nil {
		return
	}
	ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, *value, name)
}

func emitTrafficMetric(ch chan<- prometheus.Metric, desc *prometheus.Desc, name string, value *float64) {
	if value == nil {
		return
	}
	ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, *value, name)
}

func parseFloat(raw string) *float64 {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return nil
	}
	value, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return nil
	}
	return &value
}

func parseUnitNumber(raw string) *float64 {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return nil
	}
	match := valueRegex.FindString(clean)
	if match == "" {
		return nil
	}
	value, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return nil
	}
	return &value
}

func parseEARFCN(raw string) (*float64, *float64) {
	values := parseKeyedValues(raw)
	return values["DL"], values["UL"]
}

func parseKeyedValues(raw string) map[string]*float64 {
	values := map[string]*float64{}
	for _, token := range strings.Fields(strings.TrimSpace(raw)) {
		parts := strings.SplitN(token, ":", 2)
		if len(parts) != 2 {
			continue
		}
		values[strings.TrimSpace(parts[0])] = parseUnitNumber(parts[1])
	}
	return values
}

func sanitizeLabel(input string) string {
	replacer := strings.NewReplacer("[", "_", "]", "_", "-", "_", "/", "_")
	out := replacer.Replace(strings.TrimSpace(strings.ToLower(input)))
	out = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return -1
	}, out)
	if out == "" {
		return "unknown"
	}
	return out
}

func main() {
	routerURL := getenv("ROUTER_URL", "http://192.168.0.1")
	listenAddr := getenv("LISTEN_ADDR", ":9101")
	timeoutStr := getenv("SCRAPE_TIMEOUT", "5s")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		log.Fatalf("invalid SCRAPE_TIMEOUT %q: %v", timeoutStr, err)
	}

	exporter := newExporter(routerURL, timeout)
	registry := prometheus.NewRegistry()
	if err := registry.Register(exporter); err != nil {
		log.Fatalf("register exporter: %v", err)
	}

	http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	log.Printf("starting huawei-b525-exporter listen_addr=%s router_url=%s", listenAddr, routerURL)
	log.Fatal(http.ListenAndServe(listenAddr, nil))
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
