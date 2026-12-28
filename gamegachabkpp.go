package main

import (
	"fmt"
	"math/rand"
)

func main() {

	// data yayay
	coins := 100
	harga := 10
	choice := 0

	inventory := []string{}

	// egg lists yyyy
	zong := []string{"Rotten, Poo Poo"}
	common := []string{"Normal", "Bronze"}
	rare := []string{"Silver"}
	epic := []string{"Golden"}
	legendary := []string{"Diamond"}

	// programnya
	for {

		fmt.Println("GACHA TELOR")
		fmt.Println("Coins:", coins)
		fmt.Println("[1] Mulai Gacha")
		fmt.Println("[2] Inventory")
		fmt.Println("[3] Ngutang Coin")
		fmt.Println("[4] Exit")
		fmt.Print("Insert pilihan: ")

		fmt.Scan(&choice)

		switch choice {

		case 1:

			// ngecek koin
			if coins < harga {
				fmt.Println("\nyou're highkey broke gng")
				continue
			}

			// ngambil koin dr gacha
			coins -= harga
			// sistem gachanya atau bs dblg random nomornya
			randomNumber := rand.Intn(100) + 1

			var eggs string
			var rarity string
			var line string

			// ngatur rarity
			if randomNumber <= 50 {

				rarity = "ZONG!"
				eggs = zong[rand.Intn(len(zong))]
				line = "	jir gembel bgt"

			} else if randomNumber <= 75 {

				rarity = "COMMON"
				eggs = common[rand.Intn(len(common))]
				line = "	lol gembel"

			} else if randomNumber <= 85 {

				rarity = "RARE"
				eggs = rare[rand.Intn(len(rare))]
				line = "	okelah"

			} else if randomNumber <= 95 {

				rarity = "EPIC"
				eggs = epic[rand.Intn(len(epic))]
				line = "	wanjay mayan"

			} else {

				rarity = "LEGENDARY"
				eggs = legendary[rand.Intn(len(legendary))]
				line = "	hoki tuh"
			}
			// untuk masukin ke inventori
			inventory = append(inventory, eggs)

			// hasil gacha
			fmt.Println("HASIL GACHA")
			fmt.Println("Egg:", eggs)
			fmt.Println("Rarity:", rarity)
			fmt.Println(line)
			fmt.Println("Sisa Coins:", coins)

		case 2:

			// isi inventori
			fmt.Println("INVENTORY")

			if len(inventory) == 0 {

				fmt.Println("Kosong gembel")

			} else {

				for i, eggs := range inventory {
					fmt.Println(i+1, ".", eggs)
				}
			}

		case 3:
			fmt.Println("Mengisi Coins...")

			coins += 100

			fmt.Println("Selamat anda terbukti pejudi handal! +100 Coins telah ditambahkan ke akun anda.")
			fmt.Println("Saldo:", coins, "Ngutangnya jangan kebanyakan bang")
			if coins > 100 {
				fmt.Println("Buset rakus")
			}

		case 4:
			fmt.Println("Exiting Gacha System...")
			return

		default:
			fmt.Println("\ninya ssiesuai angka pilihan oy")
		}
	}
}
