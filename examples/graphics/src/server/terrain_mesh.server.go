package main

import (
	"fmt"
	"math"

	"github.com/cillian-work/roblox-go/pkg/rbx"
	"github.com/cillian-work/roblox-go/pkg/rbxapi"
)

type WaveMesh struct {
	Mesh    *rbxapi.EditableMesh
	VertIds []int64
	Grid    int
	Spacing float64
}

func (w *WaveMesh) Build(t float64) {

	for z := range w.Grid {
		for x := range w.Grid {
			fx := float64(x) * w.Spacing
			fz := float64(z) * w.Spacing
			y := math.Sin(fx*0.35+t)*1.5 + math.Cos(fz*0.35-t*0.7)*1.2

			vid := w.Mesh.AddVertex(rbx.NewVector3(fx, y, fz))
			w.VertIds = append(w.VertIds, vid)

			norm := (y + 2.7) / 5.4
			col := rbx.Color3HSV(0.55-norm*0.35, 0.8, 0.95)
			w.Mesh.AddColor(col, 1.0)
		}
	}

	for z := range w.Grid - 1 {
		for x := range w.Grid - 1 {
			i00 := w.VertIds[z*w.Grid+x]
			i10 := w.VertIds[z*w.Grid+x+1]
			i01 := w.VertIds[(z+1)*w.Grid+x]
			i11 := w.VertIds[(z+1)*w.Grid+x+1]

			w.Mesh.AddTriangle(i00, i11, i10)
			w.Mesh.AddTriangle(i00, i01, i11)
			w.Mesh.AddTriangle(i00, i10, i11)
			w.Mesh.AddTriangle(i00, i11, i01)
		}
	}
}

func main() {
	as := rbx.AssetService()

	var mesh *rbxapi.EditableMesh
	ok, err := rbx.PCall(func() {
		mesh = as.CreateEditableMesh(map[string]any{}).(*rbxapi.EditableMesh)
	})
	if !ok {
		rbx.Warn("EditableMesh unavailable (enable 'Allow Mesh / Image APIs' in Game Settings):", err)
		return
	}

	wm := &WaveMesh{
		Mesh:    mesh,
		VertIds: []int64{},
		Grid:    16,
		Spacing: 1.5,
	}
	wm.Build(0)

	ok2, err2 := rbx.PCall(func() {
		mp := as.CreateMeshPartAsync(rbx.ContentFromObject(mesh), map[string]any{})
		mp.Name = "GoWaveTerrain"
		mp.Anchored = true
		mp.Color = rbx.Color3RGB(80, 210, 255)
		mp.Material = rbx.Enum.Material.SmoothPlastic
		mp.Size = rbx.NewVector3(24, 6, 24)
		mp.Position = rbx.NewVector3(0, 6, -16)
		mp.Parent = &rbx.Workspace.Instance
	})
	if !ok2 {
		rbx.Warn("Failed to create MeshPart from EditableMesh:", err2)
	} else {
		fmt.Println("Mounted GoWaveTerrain MeshPart into Workspace at (-12, 8, -12)!")
	}

	fmt.Println("Built procedural EditableMesh with", len(wm.VertIds), "vertices")
}
