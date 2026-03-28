package main

import (
	"bufio"
	"fmt"
	"math"
	"time"
	"os"
	"strconv"
	"strings"
)

type Vec3 struct {
	X, Y, Z float64
}

type Face struct {
	A, B, C int // index ke daftar vertices
}

func parseOBJ(path string) ([]Vec3, []Face, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("gagal buka file: %v", err)
	}
	defer file.Close()

	var vertices []Vec3
	var faces []Face

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "v ") {
			parts := strings.Fields(line)
			if len(parts) < 4 {
				continue
			}
			x, _ := strconv.ParseFloat(parts[1], 64)
			y, _ := strconv.ParseFloat(parts[2], 64)
			z, _ := strconv.ParseFloat(parts[3], 64)
			vertices = append(vertices, Vec3{x, y, z})
		} else if strings.HasPrefix(line, "f ") {
			parts := strings.Fields(line)
			if len(parts) < 4 {
				continue
			}
			// format "f a b c" atau "f a//na b//nb c//nc"
			parseIndex := func(s string) int {
				val := strings.Split(s, "/")[0]
				i, _ := strconv.Atoi(val)
				return i - 1 // obj index mulai dari 1
			}
			faces = append(faces, Face{
				A: parseIndex(parts[1]),
				B: parseIndex(parts[2]),
				C: parseIndex(parts[3]),
			})
		}
	}
	return vertices, faces, nil
}

// buat bounding box
func boundingBox(vertices []Vec3) (Vec3, Vec3) {
	min := Vec3{vertices[0].X, vertices[0].Y, vertices[0].Z}
	max := Vec3{vertices[0].X, vertices[0].Y, vertices[0].Z}
	for _, v := range vertices {
		if v.X < min.X { min.X = v.X }
		if v.Y < min.Y { min.Y = v.Y }
		if v.Z < min.Z { min.Z = v.Z }
		if v.X > max.X { max.X = v.X }
		if v.Y > max.Y { max.Y = v.Y }
		if v.Z > max.Z { max.Z = v.Z }
	}
	return min, max
}

// divide and conquer
type Cube struct {
	Min, Max Vec3
	Depth    int
}

func subdivide(c Cube) []Cube {
	mid := Vec3{
		(c.Min.X + c.Max.X) / 2,
		(c.Min.Y + c.Max.Y) / 2,
		(c.Min.Z + c.Max.Z) / 2,
	}
	var children []Cube
	for ix := 0; ix < 2; ix++ {
		for iy := 0; iy < 2; iy++ {
			for iz := 0; iz < 2; iz++ {
				min := Vec3{
					X: []float64{c.Min.X, mid.X}[ix],
					Y: []float64{c.Min.Y, mid.Y}[iy],
					Z: []float64{c.Min.Z, mid.Z}[iz],
				}
				max := Vec3{
					X: []float64{mid.X, c.Max.X}[ix],
					Y: []float64{mid.Y, c.Max.Y}[iy],
					Z: []float64{mid.Z, c.Max.Z}[iz],
				}
				children = append(children, Cube{Min: min, Max: max, Depth: c.Depth + 1})
			}
		}
	}
	return children
}

// Cek apakah bounding box segitiga bersinggungan dengan kubus
func intersects(c Cube, v1, v2, v3 Vec3) bool {
	minT := Vec3{
		X: min3(v1.X, v2.X, v3.X),
		Y: min3(v1.Y, v2.Y, v3.Y),
		Z: min3(v1.Z, v2.Z, v3.Z),
	}
	maxT := Vec3{
		X: max3(v1.X, v2.X, v3.X),
		Y: max3(v1.Y, v2.Y, v3.Y),
		Z: max3(v1.Z, v2.Z, v3.Z),
	}
	return !(maxT.X < c.Min.X || minT.X > c.Max.X ||
		maxT.Y < c.Min.Y || minT.Y > c.Max.Y ||
		maxT.Z < c.Min.Z || minT.Z > c.Max.Z)
}

func min3(a, b, c float64) float64 { return math.Min(a, math.Min(b, c)) }
func max3(a, b, c float64) float64 { return math.Max(a, math.Max(b, c)) }

// rekursi voxelization
func voxelize(c Cube, vertices []Vec3, faces []Face, maxDepth int, voxels *[]Cube, nodesFormed map[int]int, nodesSkipped map[int]int) {
	nodesFormed[c.Depth]++    // catat node yg terbentuk pada depth ini

	// cek apakah kubus bersinggungan dengan model
	intersect := false
	for _, f := range faces {
		v1, v2, v3 := vertices[f.A], vertices[f.B], vertices[f.C]
		if intersects(c, v1, v2, v3) {
			intersect = true
			break
		}
	}
	if !intersect {
		nodesSkipped[c.Depth]++    // catat node yang tidak ditelusuri lagi
		return // tidak perlu lanjut
	}
	if c.Depth >= maxDepth {
		*voxels = append(*voxels, c)
		return
	}
	for _, child := range subdivide(c) {
		voxelize(child, vertices, faces, maxDepth, voxels, nodesFormed, nodesSkipped)
	}
}

// output obj
func saveVoxels(path string, voxels []Cube) error {
	out, err := os.Create(path)
	if err != nil { return err }
	defer out.Close()

	w := bufio.NewWriter(out)
	vertexIndex := 1

	for _, c := range voxels {
		min, max := c.Min, c.Max
		verts := []Vec3{
			{min.X, min.Y, min.Z}, {max.X, min.Y, min.Z}, {max.X, max.Y, min.Z}, {min.X, max.Y, min.Z},
			{min.X, min.Y, max.Z}, {max.X, min.Y, max.Z}, {max.X, max.Y, max.Z}, {min.X, max.Y, max.Z},
		}
		for _, v := range verts {
			fmt.Fprintf(w, "v %.5f %.5f %.5f\n", v.X, v.Y, v.Z)
		}
		faces := [][]int{
			{0,1,2},{0,2,3}, // bawah
			{4,5,6},{4,6,7}, // atas
			{0,1,5},{0,5,4}, // depan
			{3,2,6},{3,6,7}, // belakang
			{1,2,6},{1,6,5}, // kanan
			{0,3,7},{0,7,4}, // kiri
		}
		for _, f := range faces {
			fmt.Fprintf(w, "f %d %d %d\n",
				vertexIndex+f[0], vertexIndex+f[1], vertexIndex+f[2])
		}
		vertexIndex += 8
	}
	w.Flush()
	return nil
}

// main funct
func main() {
	var path string
	var maxDepth int

	fmt.Print("Masukkan path file .obj (contoh: ../test/apples.obj): ")
	fmt.Scanln(&path)
	fmt.Print("Masukkan tingkat kedalaman (depth) maksimum (contoh: 3): ") // semakin tinggi semakin besar waktu ekskusi
    fmt.Scanln(&maxDepth)

	startTime := time.Now() // mulai hitung waktu

	vertices, faces, err := parseOBJ(path)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	min, max := boundingBox(vertices)
	root := Cube{Min: min, Max: max, Depth: 0}

	var voxels []Cube

	// buat statistik
	nodesFormed := make(map[int]int)
	nodesSkipped := make(map[int]int)

	voxelize(root, vertices, faces, maxDepth, &voxels, nodesFormed, nodesSkipped)

	// output
	fmt.Printf("Voxelization selesai")
	fmt.Printf("Banyak voxel yang terbentuk: %d\n", len(voxels))
	fmt.Printf("Banyak vertex yang terbentuk: %d\n", len(voxels)*8)
	fmt.Printf("Banyak faces yang terbentuk: %d\n", len(voxels)*12)
	fmt.Println("\nStatistik node octree yang terbentuk:")
	for i := 1; i <= maxDepth; i++ {
		fmt.Printf("%d: %d\n", i, nodesFormed[i])
	}
	fmt.Println("\nStatistik node yang tidak perlu ditelusuri:")
	for i := 1; i <= maxDepth; i++ {
		fmt.Printf("%d: %d\n", i, nodesSkipped[i])
	}
	fmt.Printf("\nKedalaman octree: %d\n", maxDepth)
	fmt.Printf("Waktu eksekusi: %v\n", time.Since(startTime))

	saveVoxels("output_voxel.obj", voxels)
	fmt.Println("Hasil disimpan di output_voxel.obj")
}
