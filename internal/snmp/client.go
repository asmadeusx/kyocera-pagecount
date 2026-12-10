package snmp

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
)

// PrinterInfo содержит информацию о принтере
type PrinterInfo struct {
	Name      string
	Model     string
	PageCount int
}

// OID для SNMP запросов
const (
	OIDPageCount = "1.3.6.1.2.1.43.10.2.1.4.1.1" // prtMarkerLifeCount
	OIDSysName   = "1.3.6.1.2.1.1.5.0"           // sysName
	OIDSysDescr  = "1.3.6.1.2.1.1.1.0"           // sysDescr
	OIDHrDevice  = "1.3.6.1.2.1.25.3.2.1.3.1"    // hrDeviceDescr (модель Kyocera)
	OIDPrinterNm = "1.3.6.1.2.1.43.18.1.1.8.1.1" // prtGeneralPrinterName
	OIDLocation  = "1.3.6.1.2.1.1.6.0"           // sysLocation
)

// ValidateIP проверяет, что IP принадлежит локальной сети
func ValidateIP(ip string) error {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return fmt.Errorf("неверный формат IP: %s", ip)
	}

	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}

	for _, cidr := range privateRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(parsedIP) {
			return nil
		}
	}

	return fmt.Errorf("IP %s не принадлежит локальной сети (разрешены только 10.x.x.x, 172.16-31.x.x, 192.168.x.x)", ip)
}

// newClient создаёт настроенный SNMP-клиент
func newClient(ip, community string, timeout int) *gosnmp.GoSNMP {
	return &gosnmp.GoSNMP{
		Target:    ip,
		Port:      161,
		Community: community,
		Version:   gosnmp.Version2c,
		Timeout:   time.Duration(timeout) * time.Second,
		Retries:   1,
	}
}

// extractCounter извлекает int из SNMP-переменной,
// учитывая все возможные типы (Counter32/Counter64/Gauge32/Integer).
func extractCounter(variable gosnmp.SnmpPDU) (int, error) {
	switch v := variable.Value.(type) {
	case uint: // gosnmp v1.47+ для Counter32/Counter64
		return int(v), nil
	case uint32:
		return int(v), nil
	case uint64:
		return int(v), nil
	case int:
		return v, nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	default:
		return 0, fmt.Errorf("неожиданный тип счётчика: %T", variable.Value)
	}
}

// extractString извлекает строку из SNMP-переменной (OctetString).
func extractString(variable gosnmp.SnmpPDU) string {
	switch v := variable.Value.(type) {
	case []byte:
		return string(v)
	case string:
		return v
	default:
		return ""
	}
}

// GetPageCount получает счётчик страниц с принтера
func GetPageCount(ip, community string, timeout int) (int, error) {
	if err := ValidateIP(ip); err != nil {
		return 0, err
	}

	client := newClient(ip, community, timeout)
	if err := client.Connect(); err != nil {
		return 0, fmt.Errorf("ошибка подключения к %s: %w", ip, err)
	}
	defer client.Conn.Close()

	result, err := client.Get([]string{OIDPageCount})
	if err != nil {
		return 0, fmt.Errorf("SNMP запрос не удался: %w", err)
	}
	if len(result.Variables) == 0 {
		return 0, fmt.Errorf("принтер не вернул данные")
	}

	return extractCounter(result.Variables[0])
}

// GetPrinterInfo получает имя и модель принтера.
// Использует SNMP Walk для таблицы hrDeviceDescr, т.к. Kyocera
// часто оставляет sysName пустым, а sysDescr слишком общий.
func GetPrinterInfo(ip, community string, timeout int) (name, model string, err error) {
	if err := ValidateIP(ip); err != nil {
		return "", "", err
	}

	client := newClient(ip, community, timeout)
	if err := client.Connect(); err != nil {
		return "", "", fmt.Errorf("ошибка подключения к %s: %w", ip, err)
	}
	defer client.Conn.Close()

	// 1. Получаем базовую информацию (sysName, sysDescr, sysLocation)
	basicOIDs := []string{OIDSysName, OIDSysDescr, OIDLocation}
	result, err := client.Get(basicOIDs)
	if err != nil {
		return "", "", fmt.Errorf("SNMP запрос не удался: %w", err)
	}

	if len(result.Variables) < len(basicOIDs) {
		return "", "", fmt.Errorf("принтер вернул неполный ответ")
	}

	// Имя: sysName → sysLocation → IP
	name = strings.TrimSpace(extractString(result.Variables[0]))
	location := strings.TrimSpace(extractString(result.Variables[2]))
	if name == "" && location != "" {
		name = location
	}
	if name == "" {
		name = ip
	}

	// 2. Делаем SNMP Walk по таблице hrDeviceDescr для поиска модели
	// Таблица: 1.3.6.1.2.1.25.3.2.1.3 (hrDeviceDescr)
	modelOID := "1.3.6.1.2.1.25.3.2.1.3"
	err = client.BulkWalk(modelOID, func(pdu gosnmp.SnmpPDU) error {
		value := strings.TrimSpace(extractString(pdu))
		// Ищем значение, содержащее "Kyocera" или "ECOSYS" или "TASKalfa"
		lowerValue := strings.ToLower(value)
		if strings.Contains(lowerValue, "kyocera") ||
			strings.Contains(lowerValue, "ecosys") ||
			strings.Contains(lowerValue, "taskalfa") {
			model = value
			return fmt.Errorf("found") // Прерываем walk, когда нашли
		}
		return nil
	})

	// Если BulkWalk вернул ошибку "found" — это нормально, мы нашли модель
	if err != nil && err.Error() != "found" {
		// Если walk не удался, пробуем обычный Get
		modelResult, getErr := client.Get([]string{OIDHrDevice})
		if getErr == nil && len(modelResult.Variables) > 0 {
			model = strings.TrimSpace(extractString(modelResult.Variables[0]))
		}
	}

	// Fallback: если модель не найдена, используем sysDescr
	if model == "" {
		sysDescr := strings.TrimSpace(extractString(result.Variables[1]))
		if sysDescr != "" && strings.Contains(strings.ToLower(sysDescr), "kyocera") {
			model = sysDescr
		} else {
			model = "Неизвестная модель"
		}
	}

	return name, model, nil
}

// GetFullInfo получает полную информацию о принтере
func GetFullInfo(ip, community string, timeout int) (*PrinterInfo, error) {
	pageCount, err := GetPageCount(ip, community, timeout)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения счётчика: %w", err)
	}

	name, model, err := GetPrinterInfo(ip, community, timeout)
	if err != nil {
		name = ip
		model = "Неизвестно"
	}

	return &PrinterInfo{
		Name:      name,
		Model:     model,
		PageCount: pageCount,
	}, nil
}

// ParseModel извлекает модель принтера из sysDescr
func ParseModel(sysDescr string) string {
	parts := strings.Split(sysDescr, " ")
	if len(parts) >= 2 && strings.ToLower(parts[0]) == "kyocera" {
		return strings.Join(parts[1:], " ")
	}
	if len(sysDescr) > 50 {
		return sysDescr[:50] + "..."
	}
	return sysDescr
}

// FormatPageCount форматирует счётчик страниц для отображения
func FormatPageCount(count int) string {
	return strconv.Itoa(count)
}
