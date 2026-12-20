package main

import "fmt"

func main() {

	movie_length_sec := 8520

	var hours int
	var minutes int
	var seconds int
	var t int

	minutes = (movie_length_sec % 3600) / 60

	t = movie_length_sec % 3600
	fmt.Print(t, "\n")

	hours = movie_length_sec / 3600
	seconds = movie_length_sec % 60

	fmt.Printf("%dh %dmin %dsec\n", hours, minutes, seconds)

	file_size_bytes := 4_831_838_0000

	fmt.Printf("Filesize GB: %.4f \n", float64(file_size_bytes)/1024/1024/1024)
}
