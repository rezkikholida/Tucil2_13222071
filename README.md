# Deskripsi
Program ini merupakan implementasi awal pembacaan file 3D model berformat `.obj` menggunakan bahasa Go. Karena keterbatasan, algoritma *Divide and Conquer* (Octree) untuk *voxelization* secara penuh belum dapat terimplementasi. Saat ini, program mampu melakukan *parsing* file masukan, membaca data secara terstruktur, serta menghitung total jumlah titik koordinat (*Vertex*) dan sisi permukaan (*Face*) dari model 3D yang diberikan.

# Requirement
* Go (Golang) ter-*install* di sistem (versi 1.16 atau lebih baru).

# Cara Kompilasi
1. Buka Terminal atau Command Prompt.
2. Arahkan direktori (menggunakan perintah `cd`) ke dalam folder `src`.
3. Jalankan perintah kompilasi berikut:
   `go build main.go`
4. Program akan dikompilasi menjadi *executable file* di dalam folder tersebut.

# Cara Menjalankan
1. Pastikan Anda berada di dalam folder `src` pada terminal.
2. Jalankan perintah berikut:
   `go run main.go`
3. Program akan meminta *input path* lokasi file `.obj`. 
4. Ketikkan *path* file relatif atau absolut, contoh: `../test/apples.obj` lalu tekan Enter.
5. Program akan menampilkan statistik pembacaan *Vertex* dan *Face*.

# Author
Kholida Rezki Khoiriah (13222071)
