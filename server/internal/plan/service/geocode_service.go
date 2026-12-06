package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrGeocodeUnconfigured = errors.New("tencent map key is not configured")
	errTencentQuotaLimit   = errors.New("tencent map daily quota exceeded")
)

type GeocodeCandidate struct {
	Title       string  `json:"title"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	Continent   string  `json:"continent"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	Source      string  `json:"source"`
}

type GeocodeSearchResult struct {
	Items   []GeocodeCandidate `json:"items"`
	Warning string             `json:"warning,omitempty"`
}

type geocodeCacheEntry struct {
	result    GeocodeSearchResult
	expiresAt time.Time
}

type GeocodeService struct {
	key        string
	sk         string
	httpClient *http.Client

	mu    sync.RWMutex
	cache map[string]geocodeCacheEntry
}

func NewGeocodeService(key, sk string) *GeocodeService {
	return &GeocodeService{
		key: strings.TrimSpace(key),
		sk:  strings.TrimSpace(sk),
		httpClient: &http.Client{
			Timeout: 6 * time.Second,
		},
		cache: make(map[string]geocodeCacheEntry),
	}
}

func (s *GeocodeService) Enabled() bool {
	return s.key != ""
}

// ComputeTencentSig 按腾讯位置服务 WebServiceAPI GET 签名规则计算 sig：
// md5(path + "?" + sorted_raw_query + sk) 小写十六进制
func ComputeTencentSig(apiPath string, params map[string]string, sk string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sig" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString(apiPath)
	b.WriteByte('?')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(params[k])
	}
	b.WriteString(sk)

	sum := md5.Sum([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func (s *GeocodeService) buildSignedURL(apiPath string, params map[string]string) string {
	all := make(map[string]string, len(params)+1)
	for k, v := range params {
		all[k] = v
	}
	all["key"] = s.key

	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var q strings.Builder
	for i, k := range keys {
		if i > 0 {
			q.WriteByte('&')
		}
		q.WriteString(k)
		q.WriteByte('=')
		q.WriteString(url.QueryEscape(all[k]))
	}

	if s.sk != "" {
		sig := ComputeTencentSig(apiPath, all, s.sk)
		q.WriteString("&sig=")
		q.WriteString(sig)
	}

	return "https://apis.map.qq.com" + apiPath + "?" + q.String()
}

func (s *GeocodeService) doGet(ctx context.Context, apiPath string, params map[string]string) ([]byte, error) {
	reqURL := s.buildSignedURL(apiPath, params)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-legacy-url-decode", "no")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	// 打印腾讯位置服务 API 原始响应摘要（便于排查额度、签名与解析结果）
	var meta struct {
		Status    int    `json:"status"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	}
	if jsonErr := json.Unmarshal(body, &meta); jsonErr == nil {
		log.Printf("[TencentMap] path=%s params=%v http=%d status=%d message=%q request_id=%s",
			apiPath, params, resp.StatusCode, meta.Status, meta.Message, meta.RequestID)
	} else {
		log.Printf("[TencentMap] path=%s params=%v http=%d raw=%s",
			apiPath, params, resp.StatusCode, string(body))
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tencent map http status %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

// Search 根据用户输入的城市/地名查询经纬度与候选列表：
// 1) 优先调用腾讯位置服务签名 API（geocoder -> place/search -> district/search -> suggestion）
// 2) 若腾讯 API 未命中（海外地名）或触发每日配额上限(121)，自动使用内置国内外城市字典兜底
func (s *GeocodeService) Search(ctx context.Context, query string) (*GeocodeSearchResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return &GeocodeSearchResult{Items: []GeocodeCandidate{}}, nil
	}

	cacheKey := strings.ToLower(q)
	s.mu.RLock()
	if entry, ok := s.cache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
		s.mu.RUnlock()
		res := entry.result
		return &res, nil
	}
	s.mu.RUnlock()

	results := make([]GeocodeCandidate, 0, 6)
	seen := make(map[string]struct{})
	addUnique := func(c GeocodeCandidate) {
		key := fmt.Sprintf("%.3f,%.3f", c.Lat, c.Lng)
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		results = append(results, c)
	}

	quotaHit := false

	if s.Enabled() {
		// 1. 腾讯地址解析 /ws/geocoder/v1
		if primary, err := s.callGeocoder(ctx, q); err == nil && primary != nil {
			addUnique(*primary)
		} else if errors.Is(err, errTencentQuotaLimit) {
			quotaHit = true
		}

		// 2. 若尚未命中，尝试腾讯地点检索 /ws/place/v1/search（支持具体景点、古镇等）
		if len(results) == 0 {
			if items, err := s.callPlaceSearch(ctx, q); err == nil {
				for _, item := range items {
					addUnique(item)
					if len(results) >= 5 {
						break
					}
				}
			} else if errors.Is(err, errTencentQuotaLimit) {
				quotaHit = true
			}
		}

		// 3. 若仍未命中，尝试腾讯行政区划检索 /ws/district/v1/search
		if len(results) == 0 {
			if items, err := s.callDistrictSearch(ctx, q); err == nil {
				for _, item := range items {
					addUnique(item)
					if len(results) >= 5 {
						break
					}
				}
			} else if errors.Is(err, errTencentQuotaLimit) {
				quotaHit = true
			}
		}

		// 4. 补充关键词输入提示（仅在未触发配额上限且结果不足 3 条时）
		if !quotaHit && len(results) < 3 {
			if suggestions, err := s.callSuggestion(ctx, q); err == nil {
				for _, item := range suggestions {
					addUnique(item)
					if len(results) >= 6 {
						break
					}
				}
			}
		}
	}

	// 内置国内外常见城市兜底（覆盖海外城市以及腾讯 Key 未分配配额场景）
	if len(results) == 0 {
		for _, item := range lookupBuiltinCities(q) {
			addUnique(item)
			if len(results) >= 6 {
				break
			}
		}
	}

	res := GeocodeSearchResult{
		Items: results,
	}
	if quotaHit && len(results) == 0 {
		res.Warning = "腾讯地图 Key 今日配额已达上限，请在腾讯位置服务控制台「配额管理」中分配免费额度，或手动微调经纬度。"
	} else if quotaHit {
		res.Warning = "腾讯地图 Key 今日配额已达上限，已自动使用内置城市坐标匹配。"
	}

	// 仅在无配额告警且有结果时缓存 1 小时
	if !quotaHit && len(results) > 0 {
		s.mu.Lock()
		s.cache[cacheKey] = geocodeCacheEntry{
			result:    res,
			expiresAt: time.Now().Add(1 * time.Hour),
		}
		s.mu.Unlock()
	}

	return &res, nil
}

type tencentGeocoderResp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Result  struct {
		Title    string `json:"title"`
		Location struct {
			Lng float64 `json:"lng"`
			Lat float64 `json:"lat"`
		} `json:"location"`
		AddressComponents struct {
			Province string `json:"province"`
			City     string `json:"city"`
			District string `json:"district"`
		} `json:"address_components"`
	} `json:"result"`
}

func (s *GeocodeService) callGeocoder(ctx context.Context, address string) (*GeocodeCandidate, error) {
	body, err := s.doGet(ctx, "/ws/geocoder/v1", map[string]string{
		"address": address,
	})
	if err != nil {
		return nil, err
	}

	var resp tencentGeocoderResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Status == 121 {
		return nil, errTencentQuotaLimit
	}
	if resp.Status != 0 {
		return nil, fmt.Errorf("geocoder status %d: %s", resp.Status, resp.Message)
	}

	city := cleanChineseCityName(resp.Result.AddressComponents.City)
	if city == "" {
		city = cleanChineseCityName(resp.Result.AddressComponents.Province)
	}
	if city == "" {
		city = address
	}

	title := strings.TrimSpace(resp.Result.Title)
	if title == "" {
		title = city
	}
	addr := strings.TrimSpace(
		resp.Result.AddressComponents.Province +
			resp.Result.AddressComponents.City +
			resp.Result.AddressComponents.District,
	)
	if addr == "" {
		addr = title
	}

	country, code, continent := inferCountryMeta(resp.Result.AddressComponents.Province, city, address)

	return &GeocodeCandidate{
		Title:       title,
		Address:     addr,
		City:        city,
		Country:     country,
		CountryCode: code,
		Continent:   continent,
		Lat:         roundCoord(resp.Result.Location.Lat),
		Lng:         roundCoord(resp.Result.Location.Lng),
		Source:      "tencent_geocoder",
	}, nil
}

type tencentPlaceSearchResp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    []struct {
		Title    string `json:"title"`
		Address  string `json:"address"`
		Location struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
		AdInfo struct {
			Province string `json:"province"`
			City     string `json:"city"`
			District string `json:"district"`
		} `json:"ad_info"`
	} `json:"data"`
}

func (s *GeocodeService) callPlaceSearch(ctx context.Context, keyword string) ([]GeocodeCandidate, error) {
	body, err := s.doGet(ctx, "/ws/place/v1/search", map[string]string{
		"keyword":   keyword,
		"boundary":  "region(全国,0)",
		"page_size": "5",
	})
	if err != nil {
		return nil, err
	}

	var resp tencentPlaceSearchResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Status == 121 {
		return nil, errTencentQuotaLimit
	}
	if resp.Status != 0 {
		return nil, fmt.Errorf("place search status %d: %s", resp.Status, resp.Message)
	}

	out := make([]GeocodeCandidate, 0, len(resp.Data))
	for _, d := range resp.Data {
		if d.Location.Lat == 0 && d.Location.Lng == 0 {
			continue
		}
		city := cleanChineseCityName(d.AdInfo.City)
		if city == "" {
			city = cleanChineseCityName(d.AdInfo.Province)
		}
		if city == "" {
			city = d.Title
		}
		country, code, continent := inferCountryMeta(d.AdInfo.Province, city, d.Title)
		out = append(out, GeocodeCandidate{
			Title:       d.Title,
			Address:     d.Address,
			City:        city,
			Country:     country,
			CountryCode: code,
			Continent:   continent,
			Lat:         roundCoord(d.Location.Lat),
			Lng:         roundCoord(d.Location.Lng),
			Source:      "tencent_place",
		})
	}
	return out, nil
}

type tencentDistrictResp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Result  [][]struct {
		Name     string `json:"name"`
		Fullname string `json:"fullname"`
		Address  string `json:"address"`
		Location struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
	} `json:"result"`
}

func (s *GeocodeService) callDistrictSearch(ctx context.Context, keyword string) ([]GeocodeCandidate, error) {
	body, err := s.doGet(ctx, "/ws/district/v1/search", map[string]string{
		"keyword": keyword,
	})
	if err != nil {
		return nil, err
	}

	var resp tencentDistrictResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Status == 121 {
		return nil, errTencentQuotaLimit
	}
	if resp.Status != 0 {
		return nil, fmt.Errorf("district search status %d: %s", resp.Status, resp.Message)
	}

	out := make([]GeocodeCandidate, 0)
	for _, group := range resp.Result {
		for _, d := range group {
			if d.Location.Lat == 0 && d.Location.Lng == 0 {
				continue
			}
			city := cleanChineseCityName(d.Name)
			if city == "" {
				city = cleanChineseCityName(d.Fullname)
			}
			country, code, continent := inferCountryMeta(d.Address, city, d.Fullname)
			out = append(out, GeocodeCandidate{
				Title:       d.Fullname,
				Address:     d.Address,
				City:        city,
				Country:     country,
				CountryCode: code,
				Continent:   continent,
				Lat:         roundCoord(d.Location.Lat),
				Lng:         roundCoord(d.Location.Lng),
				Source:      "tencent_district",
			})
		}
	}
	return out, nil
}

type tencentSuggestionResp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    []struct {
		Title    string `json:"title"`
		Address  string `json:"address"`
		Province string `json:"province"`
		City     string `json:"city"`
		District string `json:"district"`
		Location struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
	} `json:"data"`
}

func (s *GeocodeService) callSuggestion(ctx context.Context, keyword string) ([]GeocodeCandidate, error) {
	body, err := s.doGet(ctx, "/ws/place/v1/suggestion", map[string]string{
		"keyword":   keyword,
		"page_size": "5",
	})
	if err != nil {
		return nil, err
	}

	var resp tencentSuggestionResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Status == 121 {
		return nil, errTencentQuotaLimit
	}
	if resp.Status != 0 {
		return nil, fmt.Errorf("suggestion status %d: %s", resp.Status, resp.Message)
	}

	out := make([]GeocodeCandidate, 0, len(resp.Data))
	for _, d := range resp.Data {
		if d.Location.Lat == 0 && d.Location.Lng == 0 {
			continue
		}
		city := cleanChineseCityName(d.City)
		if city == "" {
			city = cleanChineseCityName(d.Province)
		}
		if city == "" {
			city = d.Title
		}
		country, code, continent := inferCountryMeta(d.Province, city, d.Title)
		out = append(out, GeocodeCandidate{
			Title:       d.Title,
			Address:     d.Address,
			City:        city,
			Country:     country,
			CountryCode: code,
			Continent:   continent,
			Lat:         roundCoord(d.Location.Lat),
			Lng:         roundCoord(d.Location.Lng),
			Source:      "tencent_suggestion",
		})
	}
	return out, nil
}

func cleanChineseCityName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	runes := []rune(s)
	if len(runes) > 2 && runes[len(runes)-1] == '市' {
		return string(runes[:len(runes)-1])
	}
	return s
}

func roundCoord(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func inferCountryMeta(province, city, raw string) (country, code, continent string) {
	combined := province + " " + city + " " + raw
	if strings.Contains(combined, "台湾") || strings.Contains(combined, "台北") || strings.Contains(combined, "高雄") {
		return "中国台湾", "158", "亚洲"
	}
	return "中国", "156", "亚洲"
}

// 内置国内外高频旅游城市兜底表（在海外搜索或腾讯 Key 免费配额打满时无缝兜底）
var builtinCities = []GeocodeCandidate{
	// 国内主要与热门旅游城市
	{Title: "深圳市", Address: "广东省深圳市", City: "深圳", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 22.5431, Lng: 114.0579, Source: "builtin"},
	{Title: "广州市", Address: "广东省广州市", City: "广州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 23.1291, Lng: 113.2644, Source: "builtin"},
	{Title: "珠海市", Address: "广东省珠海市", City: "珠海", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 22.2710, Lng: 113.5767, Source: "builtin"},
	{Title: "潮州市", Address: "广东省潮州市", City: "潮州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 23.6569, Lng: 116.6226, Source: "builtin"},
	{Title: "汕头市", Address: "广东省汕头市", City: "汕头", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 23.3541, Lng: 116.6819, Source: "builtin"},
	{Title: "北京市", Address: "北京市", City: "北京", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 39.9042, Lng: 116.4074, Source: "builtin"},
	{Title: "上海市", Address: "上海市", City: "上海", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 31.2304, Lng: 121.4737, Source: "builtin"},
	{Title: "天津市", Address: "天津市", City: "天津", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 39.0842, Lng: 117.2010, Source: "builtin"},
	{Title: "重庆市", Address: "重庆市", City: "重庆", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.4316, Lng: 106.9123, Source: "builtin"},
	{Title: "成都市", Address: "四川省成都市", City: "成都", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 30.5728, Lng: 104.0668, Source: "builtin"},
	{Title: "九寨沟", Address: "四川省阿坝藏族羌族自治州", City: "九寨沟", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 33.2600, Lng: 103.9186, Source: "builtin"},
	{Title: "稻城亚丁", Address: "四川省甘孜藏族自治州", City: "稻城亚丁", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.0486, Lng: 100.3016, Source: "builtin"},
	{Title: "杭州市", Address: "浙江省杭州市", City: "杭州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 30.2741, Lng: 120.1551, Source: "builtin"},
	{Title: "宁波市", Address: "浙江省宁波市", City: "宁波", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.8683, Lng: 121.5440, Source: "builtin"},
	{Title: "舟山市", Address: "浙江省舟山市", City: "舟山", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.9855, Lng: 122.2066, Source: "builtin"},
	{Title: "南京市", Address: "江苏省南京市", City: "南京", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 32.0603, Lng: 118.7969, Source: "builtin"},
	{Title: "苏州市", Address: "江苏省苏州市", City: "苏州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 31.2989, Lng: 120.5853, Source: "builtin"},
	{Title: "扬州市", Address: "江苏省扬州市", City: "扬州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 32.3942, Lng: 119.4129, Source: "builtin"},
	{Title: "无锡市", Address: "江苏省无锡市", City: "无锡", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 31.4912, Lng: 120.3119, Source: "builtin"},
	{Title: "武汉市", Address: "湖北省武汉市", City: "武汉", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 30.5928, Lng: 114.3055, Source: "builtin"},
	{Title: "恩施", Address: "湖北省恩施土家族苗族自治州", City: "恩施", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 30.2722, Lng: 109.4882, Source: "builtin"},
	{Title: "长沙市", Address: "湖南省长沙市", City: "长沙", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 28.2282, Lng: 112.9388, Source: "builtin"},
	{Title: "张家界市", Address: "湖南省张家界市", City: "张家界", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.1171, Lng: 110.4792, Source: "builtin"},
	{Title: "厦门市", Address: "福建省厦门市", City: "厦门", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 24.4798, Lng: 118.0894, Source: "builtin"},
	{Title: "鼓浪屿", Address: "福建省厦门市思明区鼓浪屿", City: "厦门", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 24.4446, Lng: 118.0672, Source: "builtin"},
	{Title: "泉州市", Address: "福建省泉州市", City: "泉州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 24.8741, Lng: 118.6757, Source: "builtin"},
	{Title: "福州市", Address: "福建省福州市", City: "福州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 26.0745, Lng: 119.2965, Source: "builtin"},
	{Title: "桂林市", Address: "广西壮族自治区桂林市", City: "桂林", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 25.2736, Lng: 110.2900, Source: "builtin"},
	{Title: "阳朔", Address: "广西壮族自治区桂林市阳朔县", City: "阳朔", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 24.7784, Lng: 110.4966, Source: "builtin"},
	{Title: "北海市", Address: "广西壮族自治区北海市", City: "北海", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 21.4813, Lng: 109.1199, Source: "builtin"},
	{Title: "南宁市", Address: "广西壮族自治区南宁市", City: "南宁", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 22.8170, Lng: 108.3665, Source: "builtin"},
	{Title: "昆明市", Address: "云南省昆明市", City: "昆明", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 24.8801, Lng: 102.8329, Source: "builtin"},
	{Title: "大理", Address: "云南省大理白族自治州", City: "大理", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 25.6065, Lng: 100.2676, Source: "builtin"},
	{Title: "丽江市", Address: "云南省丽江市", City: "丽江", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 26.8550, Lng: 100.2277, Source: "builtin"},
	{Title: "香格里拉", Address: "云南省迪庆藏族自治州", City: "香格里拉", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 27.8269, Lng: 99.7060, Source: "builtin"},
	{Title: "西双版纳", Address: "云南省西双版纳傣族自治州", City: "西双版纳", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 22.0077, Lng: 100.7979, Source: "builtin"},
	{Title: "贵阳市", Address: "贵州省贵阳市", City: "贵阳", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 26.6470, Lng: 106.6302, Source: "builtin"},
	{Title: "西安市", Address: "陕西省西安市", City: "西安", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 34.3416, Lng: 108.9398, Source: "builtin"},
	{Title: "洛阳市", Address: "河南省洛阳市", City: "洛阳", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 34.6197, Lng: 112.4540, Source: "builtin"},
	{Title: "郑州市", Address: "河南省郑州市", City: "郑州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 34.7466, Lng: 113.6253, Source: "builtin"},
	{Title: "青岛市", Address: "山东省青岛市", City: "青岛", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 36.0671, Lng: 120.3826, Source: "builtin"},
	{Title: "威海市", Address: "山东省威海市", City: "威海", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 37.5131, Lng: 122.1204, Source: "builtin"},
	{Title: "烟台市", Address: "山东省烟台市", City: "烟台", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 37.4638, Lng: 121.4479, Source: "builtin"},
	{Title: "济南市", Address: "山东省济南市", City: "济南", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 36.6512, Lng: 117.1201, Source: "builtin"},
	{Title: "景德镇市", Address: "江西省景德镇市", City: "景德镇", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.2688, Lng: 117.1784, Source: "builtin"},
	{Title: "南昌市", Address: "江西省南昌市", City: "南昌", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 28.6829, Lng: 115.8582, Source: "builtin"},
	{Title: "黄山市", Address: "安徽省黄山市", City: "黄山", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.7147, Lng: 118.3375, Source: "builtin"},
	{Title: "合肥市", Address: "安徽省合肥市", City: "合肥", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 31.8206, Lng: 117.2272, Source: "builtin"},
	{Title: "三亚市", Address: "海南省三亚市", City: "三亚", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 18.2528, Lng: 109.5119, Source: "builtin"},
	{Title: "海口市", Address: "海南省海口市", City: "海口", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 20.0440, Lng: 110.1999, Source: "builtin"},
	{Title: "万宁市", Address: "海南省万宁市", City: "万宁", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 18.7953, Lng: 110.3897, Source: "builtin"},
	{Title: "大连市", Address: "辽宁省大连市", City: "大连", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 38.9140, Lng: 121.6147, Source: "builtin"},
	{Title: "沈阳市", Address: "辽宁省沈阳市", City: "沈阳", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 41.8057, Lng: 123.4315, Source: "builtin"},
	{Title: "哈尔滨市", Address: "黑龙江省哈尔滨市", City: "哈尔滨", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 45.8038, Lng: 126.5350, Source: "builtin"},
	{Title: "长春市", Address: "吉林省长春市", City: "长春", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 43.8171, Lng: 125.3235, Source: "builtin"},
	{Title: "延吉市", Address: "吉林省延边朝鲜族自治州", City: "延吉", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 42.8913, Lng: 129.5089, Source: "builtin"},
	{Title: "呼伦贝尔市", Address: "内蒙古自治区呼伦贝尔市", City: "呼伦贝尔", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 49.2116, Lng: 119.7657, Source: "builtin"},
	{Title: "拉萨市", Address: "西藏自治区拉萨市", City: "拉萨", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.6525, Lng: 91.1721, Source: "builtin"},
	{Title: "林芝市", Address: "西藏自治区林芝市", City: "林芝", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 29.6491, Lng: 94.3615, Source: "builtin"},
	{Title: "乌鲁木齐市", Address: "新疆维吾尔自治区乌鲁木齐市", City: "乌鲁木齐", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 43.8256, Lng: 87.6168, Source: "builtin"},
	{Title: "阿勒泰", Address: "新疆维吾尔自治区阿勒泰地区", City: "阿勒泰", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 47.8449, Lng: 88.1413, Source: "builtin"},
	{Title: "喀纳斯", Address: "新疆维吾尔自治区阿勒泰地区喀纳斯", City: "喀纳斯", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 48.7166, Lng: 87.0324, Source: "builtin"},
	{Title: "伊犁", Address: "新疆维吾尔自治区伊犁哈萨克自治州", City: "伊犁", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 43.9168, Lng: 81.3241, Source: "builtin"},
	{Title: "喀什市", Address: "新疆维吾尔自治区喀什地区", City: "喀什", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 39.4677, Lng: 75.9898, Source: "builtin"},
	{Title: "敦煌市", Address: "甘肃省酒泉市敦煌市", City: "敦煌", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 40.1421, Lng: 94.6620, Source: "builtin"},
	{Title: "兰州市", Address: "甘肃省兰州市", City: "兰州", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 36.0611, Lng: 103.8343, Source: "builtin"},
	{Title: "西宁市", Address: "青海省西宁市", City: "西宁", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 36.6171, Lng: 101.7782, Source: "builtin"},
	{Title: "香港", Address: "香港特别行政区", City: "香港", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 22.3193, Lng: 114.1694, Source: "builtin"},
	{Title: "澳门", Address: "澳门特别行政区", City: "澳门", Country: "中国", CountryCode: "156", Continent: "亚洲", Lat: 22.1987, Lng: 113.5439, Source: "builtin"},
	{Title: "台北市", Address: "中国台湾省台北市", City: "台北", Country: "中国台湾", CountryCode: "158", Continent: "亚洲", Lat: 25.0330, Lng: 121.5654, Source: "builtin"},

	// 海外热门旅游城市
	{Title: "东京", Address: "日本 · 东京都", City: "东京", Country: "日本", CountryCode: "392", Continent: "亚洲", Lat: 35.6762, Lng: 139.6503, Source: "builtin"},
	{Title: "大阪", Address: "日本 · 大阪府", City: "大阪", Country: "日本", CountryCode: "392", Continent: "亚洲", Lat: 34.6937, Lng: 135.5023, Source: "builtin"},
	{Title: "京都", Address: "日本 · 京都府", City: "京都", Country: "日本", CountryCode: "392", Continent: "亚洲", Lat: 35.0116, Lng: 135.7681, Source: "builtin"},
	{Title: "札幌", Address: "日本 · 北海道", City: "札幌", Country: "日本", CountryCode: "392", Continent: "亚洲", Lat: 43.0618, Lng: 141.3545, Source: "builtin"},
	{Title: "福冈", Address: "日本 · 九州", City: "福冈", Country: "日本", CountryCode: "392", Continent: "亚洲", Lat: 33.5902, Lng: 130.4017, Source: "builtin"},
	{Title: "冲绳", Address: "日本 · 冲绳县", City: "冲绳", Country: "日本", CountryCode: "392", Continent: "亚洲", Lat: 26.2124, Lng: 127.6809, Source: "builtin"},
	{Title: "首尔", Address: "韩国 · 首尔特别市", City: "首尔", Country: "韩国", CountryCode: "410", Continent: "亚洲", Lat: 37.5665, Lng: 126.9780, Source: "builtin"},
	{Title: "釜山", Address: "韩国 · 釜山广域市", City: "釜山", Country: "韩国", CountryCode: "410", Continent: "亚洲", Lat: 35.1796, Lng: 129.0756, Source: "builtin"},
	{Title: "济州岛", Address: "韩国 · 济州特别自治道", City: "济州岛", Country: "韩国", CountryCode: "410", Continent: "亚洲", Lat: 33.4996, Lng: 126.5312, Source: "builtin"},
	{Title: "新加坡", Address: "新加坡", City: "新加坡", Country: "新加坡", CountryCode: "702", Continent: "亚洲", Lat: 1.3521, Lng: 103.8198, Source: "builtin"},
	{Title: "吉隆坡", Address: "马来西亚", City: "吉隆坡", Country: "马来西亚", CountryCode: "458", Continent: "亚洲", Lat: 3.1390, Lng: 101.6869, Source: "builtin"},
	{Title: "曼谷", Address: "泰国", City: "曼谷", Country: "泰国", CountryCode: "764", Continent: "亚洲", Lat: 13.7563, Lng: 100.5018, Source: "builtin"},
	{Title: "清迈", Address: "泰国", City: "清迈", Country: "泰国", CountryCode: "764", Continent: "亚洲", Lat: 18.7883, Lng: 98.9853, Source: "builtin"},
	{Title: "普吉岛", Address: "泰国", City: "普吉岛", Country: "泰国", CountryCode: "764", Continent: "亚洲", Lat: 7.8804, Lng: 98.3923, Source: "builtin"},
	{Title: "巴厘岛", Address: "印度尼西亚", City: "巴厘岛", Country: "印度尼西亚", CountryCode: "360", Continent: "亚洲", Lat: -8.3405, Lng: 115.0920, Source: "builtin"},
	{Title: "河内", Address: "越南", City: "河内", Country: "越南", CountryCode: "704", Continent: "亚洲", Lat: 21.0285, Lng: 105.8542, Source: "builtin"},
	{Title: "迪拜", Address: "阿联酋", City: "迪拜", Country: "阿联酋", CountryCode: "784", Continent: "亚洲", Lat: 25.2048, Lng: 55.2708, Source: "builtin"},
	{Title: "巴黎", Address: "法国", City: "巴黎", Country: "法国", CountryCode: "250", Continent: "欧洲", Lat: 48.8566, Lng: 2.3522, Source: "builtin"},
	{Title: "伦敦", Address: "英国", City: "伦敦", Country: "英国", CountryCode: "826", Continent: "欧洲", Lat: 51.5074, Lng: -0.1278, Source: "builtin"},
	{Title: "罗马", Address: "意大利", City: "罗马", Country: "意大利", CountryCode: "380", Continent: "欧洲", Lat: 41.9028, Lng: 12.4964, Source: "builtin"},
	{Title: "米兰", Address: "意大利", City: "米兰", Country: "意大利", CountryCode: "380", Continent: "欧洲", Lat: 45.4642, Lng: 9.1900, Source: "builtin"},
	{Title: "威尼斯", Address: "意大利", City: "威尼斯", Country: "意大利", CountryCode: "380", Continent: "欧洲", Lat: 45.4408, Lng: 12.3155, Source: "builtin"},
	{Title: "巴塞罗那", Address: "西班牙", City: "巴塞罗那", Country: "西班牙", CountryCode: "724", Continent: "欧洲", Lat: 41.3874, Lng: 2.1686, Source: "builtin"},
	{Title: "马德里", Address: "西班牙", City: "马德里", Country: "西班牙", CountryCode: "724", Continent: "欧洲", Lat: 40.4168, Lng: -3.7038, Source: "builtin"},
	{Title: "苏黎世", Address: "瑞士", City: "苏黎世", Country: "瑞士", CountryCode: "756", Continent: "欧洲", Lat: 47.3769, Lng: 8.5417, Source: "builtin"},
	{Title: "因特拉肯", Address: "瑞士", City: "因特拉肯", Country: "瑞士", CountryCode: "756", Continent: "欧洲", Lat: 46.6863, Lng: 7.8632, Source: "builtin"},
	{Title: "慕尼黑", Address: "德国", City: "慕尼黑", Country: "德国", CountryCode: "276", Continent: "欧洲", Lat: 48.1351, Lng: 11.5820, Source: "builtin"},
	{Title: "阿姆斯特丹", Address: "荷兰", City: "阿姆斯特丹", Country: "荷兰", CountryCode: "528", Continent: "欧洲", Lat: 52.3676, Lng: 4.9041, Source: "builtin"},
	{Title: "维也纳", Address: "奥地利", City: "维也纳", Country: "奥地利", CountryCode: "040", Continent: "欧洲", Lat: 48.2082, Lng: 16.3738, Source: "builtin"},
	{Title: "布拉格", Address: "捷克", City: "布拉格", Country: "捷克", CountryCode: "203", Continent: "欧洲", Lat: 50.0755, Lng: 14.4378, Source: "builtin"},
	{Title: "雅典", Address: "希腊", City: "雅典", Country: "希腊", CountryCode: "300", Continent: "欧洲", Lat: 37.9838, Lng: 23.7275, Source: "builtin"},
	{Title: "雷克雅未克", Address: "冰岛", City: "雷克雅未克", Country: "冰岛", CountryCode: "352", Continent: "欧洲", Lat: 64.1466, Lng: -21.9426, Source: "builtin"},
	{Title: "伊斯坦布尔", Address: "土耳其", City: "伊斯坦布尔", Country: "土耳其", CountryCode: "792", Continent: "欧洲", Lat: 41.0082, Lng: 28.9784, Source: "builtin"},
	{Title: "纽约", Address: "美国", City: "纽约", Country: "美国", CountryCode: "840", Continent: "北美洲", Lat: 40.7128, Lng: -74.0060, Source: "builtin"},
	{Title: "洛杉矶", Address: "美国", City: "洛杉矶", Country: "美国", CountryCode: "840", Continent: "北美洲", Lat: 34.0522, Lng: -118.2437, Source: "builtin"},
	{Title: "旧金山", Address: "美国", City: "旧金山", Country: "美国", CountryCode: "840", Continent: "北美洲", Lat: 37.7749, Lng: -122.4194, Source: "builtin"},
	{Title: "温哥华", Address: "加拿大", City: "温哥华", Country: "加拿大", CountryCode: "124", Continent: "北美洲", Lat: 49.2827, Lng: -123.1207, Source: "builtin"},
	{Title: "悉尼", Address: "澳大利亚", City: "悉尼", Country: "澳大利亚", CountryCode: "036", Continent: "大洋洲", Lat: -33.8688, Lng: 151.2093, Source: "builtin"},
	{Title: "墨尔本", Address: "澳大利亚", City: "墨尔本", Country: "澳大利亚", CountryCode: "036", Continent: "大洋洲", Lat: -37.8136, Lng: 144.9631, Source: "builtin"},
	{Title: "皇后镇", Address: "新西兰", City: "皇后镇", Country: "新西兰", CountryCode: "554", Continent: "大洋洲", Lat: -45.0312, Lng: 168.6626, Source: "builtin"},
	{Title: "奥克兰", Address: "新西兰", City: "奥克兰", Country: "新西兰", CountryCode: "554", Continent: "大洋洲", Lat: -36.8485, Lng: 174.7633, Source: "builtin"},
	{Title: "开罗", Address: "埃及", City: "开罗", Country: "埃及", CountryCode: "818", Continent: "非洲", Lat: 30.0444, Lng: 31.2357, Source: "builtin"},
	{Title: "马拉喀什", Address: "摩洛哥", City: "马拉喀什", Country: "摩洛哥", CountryCode: "504", Continent: "非洲", Lat: 31.6295, Lng: -7.9811, Source: "builtin"},
}

func lookupBuiltinCities(q string) []GeocodeCandidate {
	cleanQ := cleanChineseCityName(q)
	exact := make([]GeocodeCandidate, 0, 2)
	fuzzy := make([]GeocodeCandidate, 0, 6)

	for _, c := range builtinCities {
		if c.City == cleanQ || c.Title == q || c.City == q {
			exact = append(exact, c)
		} else if strings.Contains(c.Title, q) || strings.Contains(c.City, cleanQ) || strings.Contains(q, c.City) {
			fuzzy = append(fuzzy, c)
		}
	}
	return append(exact, fuzzy...)
}
