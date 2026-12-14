package main

import (
	"fmt"
)

const nMAX = 100

type Monster struct {
	nama    string
	hp      int
	attack  int
	defense int
	speed   int
}

type TabMonster [nMAX]Monster

// Procedure isiData: membaca data monster
func isiData(T *TabMonster, n *int) {
	fmt.Scan(n)

	for i := 0; i < *n; i++ {
		fmt.Scan(&T[i].nama, &T[i].hp, &T[i].attack, &T[i].defense, &T[i].speed)
	}
}

// Function cariHPMax: mencari nama monster dengan HP tertinggi
func cariHPMax(T TabMonster, n int) string {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].hp > T[idx].hp {
			idx = i
		}
	}
	return T[idx].nama
}

// Function cariHPMin: mencari nama monster dengan HP terendah
func cariHPMin(T TabMonster, n int) string {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].hp < T[idx].hp {
			idx = i
		}
	}
	return T[idx].nama
}

// Function cariMonster: mencari monster berdasarkan nama
// Return: monster yang ditemukan dan boolean status (true jika ditemukan, false jika tidak)
func cariMonster(T TabMonster, n int, x string) (Monster, bool) {
	for i := 0; i < n; i++ {
		if T[i].nama == x {
			return T[i], true
		}
	}
	// Return zero value Monster dan false jika tidak ditemukan
	return Monster{}, false
}

func main() {
	var T TabMonster
	var n int

	// Input data monster
	isiData(&T, &n)

	if n < 1 || n > nMAX {
		fmt.Println("Data tidak valid")
		return
	}

	// Mencari HP max dan min
	namaHPMax := cariHPMax(T, n)
	namaHPMin := cariHPMin(T, n)

	fmt.Println(namaHPMax)
	fmt.Println(namaHPMin)

	// Proses query pencarian monster
	var query string
	for {
		_, err := fmt.Scanln(&query)
		if err != nil {
			break
		}

		monster, found := cariMonster(T, n, query)
		if found {
			fmt.Printf("%s %d %d %d %d\n", monster.nama, monster.hp, monster.attack, monster.defense, monster.speed)
		} else {
			fmt.Println("Monster tidak ditemukan")
		}
	}
}
