package main 

const nMax = 1000

type tabInt [nMax]int

func main () {
	var data := tabInt{18, 7, 25, 7, 31}
	n := 6
	aktif := data[:n]

	fmt.Println("jumlah data pada variabel aktif adalah:", len(aktif))
}