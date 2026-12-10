package main

import (
	"fmt"
	"os"

	"github.com/asmadeusx/kyocera-pagecount/internal/snmp"
)

func main() {
	// Минимальная проверка аргументов
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	ip := os.Args[1]
	community := "public"
	timeout := 2

	// Парсим опциональные аргументы (community, timeout)
	// Пропускаем флаги (--walk)
	argIdx := 2
	for argIdx < len(os.Args) && os.Args[argIdx] != "--walk" {
		switch argIdx {
		case 2:
			community = os.Args[argIdx]
		case 3:
			fmt.Sscanf(os.Args[argIdx], "%d", &timeout)
		}
		argIdx++
	}

	// Режим диагностики: SNMP Walk по указанному OID
	if argIdx < len(os.Args) && os.Args[argIdx] == "--walk" {
		if argIdx+1 >= len(os.Args) {
			fmt.Println("❌ Укажите OID для Walk")
			fmt.Println("Пример: testsnmp 192.168.5.16 public 2 --walk 1.3.6.1.2.1.43.18")
			os.Exit(1)
		}
		walkOID := os.Args[argIdx+1]
		fmt.Printf("🔬 Режим диагностики: SNMP Walk по %s на %s\n\n", walkOID, ip)
		if err := snmp.WalkAndPrint(ip, community, timeout, walkOID); err != nil {
			fmt.Printf("❌ Ошибка Walk: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Обычный режим опроса
	fmt.Printf("Опрос принтера %s...\n", ip)
	fmt.Printf("Community: %s, Timeout: %d сек\n\n", community, timeout)

	// 1. Счётчик страниц
	fmt.Println("1. Получение счётчика страниц...")
	pageCount, err := snmp.GetPageCount(ip, community, timeout)
	if err != nil {
		fmt.Printf("   ❌ Ошибка: %v\n", err)
	} else {
		fmt.Printf("   ✅ Счётчик страниц: %s\n", snmp.FormatPageCount(pageCount))
	}

	// 2. Информация о принтере
	fmt.Println("\n2. Получение информации о принтере...")
	name, model, err := snmp.GetPrinterInfo(ip, community, timeout)
	if err != nil {
		fmt.Printf("   ❌ Ошибка: %v\n", err)
	} else {
		fmt.Printf("   ✅ Имя: %s\n", name)
		fmt.Printf("   ✅ Модель: %s\n", model)
	}

	// 3. Полная информация
	fmt.Println("\n3. Полная информация...")
	info, err := snmp.GetFullInfo(ip, community, timeout)
	if err != nil {
		fmt.Printf("   ❌ Ошибка: %v\n", err)
	} else {
		fmt.Printf("   ✅ Имя: %s\n", info.Name)
		fmt.Printf("   ✅ Модель: %s\n", info.Model)
		fmt.Printf("   ✅ Счётчик: %s\n", snmp.FormatPageCount(info.PageCount))
	}
}

func printUsage() {
	fmt.Println("Kyocera PageCount — SNMP Diagnostic Tool")
	fmt.Println()
	fmt.Println("Использование:")
	fmt.Println("  testsnmp <IP> [community] [timeout]")
	fmt.Println("  testsnmp <IP> [community] [timeout] --walk <OID>")
	fmt.Println()
	fmt.Println("Примеры:")
	fmt.Println("  testsnmp 192.168.5.16 public 2")
	fmt.Println("  testsnmp 192.168.5.16 public 2 --walk 1.3.6.1.2.1.43.18")
	fmt.Println("  testsnmp 192.168.5.16 public 2 --walk 1.3.6.1.4.1.1347.43.10.1.1")
}
