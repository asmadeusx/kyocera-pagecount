package main

import (
	"fmt"
	"os"

	"github.com/asmadeusx/kyocera-pagecount/internal/snmp"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Использование: testsnmp <IP> [community] [timeout]")
		fmt.Println("Пример: testsnmp 192.168.1.100 public 2")
		os.Exit(1)
	}

	ip := os.Args[1]
	community := "public"
	timeout := 2

	if len(os.Args) >= 3 {
		community = os.Args[2]
	}

	if len(os.Args) >= 4 {
		fmt.Sscanf(os.Args[3], "%d", &timeout)
	}

	fmt.Printf("Опрос принтера %s...\n", ip)
	fmt.Printf("Community: %s, Timeout: %d сек\n\n", community, timeout)

	// Получение счётчика страниц
	fmt.Println("1. Получение счётчика страниц...")
	pageCount, err := snmp.GetPageCount(ip, community, timeout)
	if err != nil {
		fmt.Printf("   ❌ Ошибка: %v\n", err)
	} else {
		fmt.Printf("   ✅ Счётчик страниц: %s\n", snmp.FormatPageCount(pageCount))
	}

	// Получение информации о принтере
	fmt.Println("\n2. Получение информации о принтере...")
	name, model, err := snmp.GetPrinterInfo(ip, community, timeout)
	if err != nil {
		fmt.Printf("   ❌ Ошибка: %v\n", err)
	} else {
		fmt.Printf("   ✅ Имя: %s\n", name)
		fmt.Printf("   ✅ Модель: %s\n", model)
	}

	// Полная информация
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
