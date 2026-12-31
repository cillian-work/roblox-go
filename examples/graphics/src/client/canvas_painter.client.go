package main

import (
	"fmt"
	"math"

	"github.com/cillian-work/roblox-go/pkg/rbx"
	"github.com/cillian-work/roblox-go/pkg/rbxapi"
)

type RadarCanvas struct {
	Image  *rbxapi.EditableImage
	Size   int
	Center rbx.Vector2
	Angle  float64
}

func (rc *RadarCanvas) ClearAndDrawRings() {
	bg := rbx.Color3RGB(10, 18, 28)
	gridColor := rbx.Color3RGB(28, 180, 120)
	combine := rbxapi.Enum.ImageCombineType.Overwrite
	aa := rbxapi.Enum.AntiAliasing.Enabled
	alpha := rbxapi.Enum.ImageAlphaType.Default

	rc.Image.DrawRectangle(
		rbx.NewVector2(0, 0),
		rbx.NewVector2(float64(rc.Size), float64(rc.Size)),
		bg,
		0,
		combine,
		alpha,
	)

	for ring := 1; ring <= 4; ring++ {
		radius := ring * 26
		rc.Image.DrawCircle(rc.Center, radius, gridColor, 0.45, combine, aa, alpha)
	}

	maxCoord := float64(rc.Size - 1)
	half := float64(rc.Size) / 2
	rc.Image.DrawLine(rbx.NewVector2(0, half), rbx.NewVector2(maxCoord, half), gridColor, 0.6, combine, aa, alpha)
	rc.Image.DrawLine(rbx.NewVector2(half, 0), rbx.NewVector2(half, maxCoord), gridColor, 0.6, combine, aa, alpha)
}

func (rc *RadarCanvas) DrawSweep(dt float64) {
	rc.Angle += dt * 2.2
	sweepColor := rbx.Color3RGB(70, 255, 165)
	combine := rbxapi.Enum.ImageCombineType.AlphaBlend
	aa := rbxapi.Enum.AntiAliasing.Enabled
	alpha := rbxapi.Enum.ImageAlphaType.Default

	lenR := float64(rc.Size) * 0.45
	x2 := rc.Center.X + math.Cos(rc.Angle)*lenR
	y2 := rc.Center.Y + math.Sin(rc.Angle)*lenR

	rc.Image.DrawLine(rc.Center, rbx.NewVector2(x2, y2), sweepColor, 0, combine, aa, alpha)
	tx := rc.Center.X + math.Cos(rc.Angle-0.18)*lenR
	ty := rc.Center.Y + math.Sin(rc.Angle-0.18)*lenR
	rc.Image.DrawLine(rc.Center, rbx.NewVector2(tx, ty), sweepColor, 0.55, combine, aa, alpha)
	rc.Image.DrawCircle(rbx.NewVector2(x2, y2), 6, sweepColor, 0.15, combine, aa, alpha)
}

func main() {
	const canvasSize = 256
	as := rbx.AssetService()
	var img *rbxapi.EditableImage
	ok, err := rbx.PCall(func() {
		img = as.CreateEditableImage(map[string]any{
			"Size": rbx.NewVector2(canvasSize, canvasSize),
		}).(*rbxapi.EditableImage)
	})
	if !ok {
		rbx.Warn("EditableImage unavailable (enable 'Allow Mesh / Image APIs' in Game Settings):", err)
		return
	}

	radar := &RadarCanvas{
		Image:  img,
		Size:   canvasSize,
		Center: rbx.NewVector2(canvasSize/2, canvasSize/2),
	}
	radar.ClearAndDrawRings()

	localPlayer := rbx.Players().LocalPlayer
	playerGui := localPlayer.WaitForChild("PlayerGui")
	gui := rbx.NewInstance("ScreenGui")
	gui.Name = "GoRadarHUD"
	gui.Parent = playerGui

	label := rbx.NewInstance("ImageLabel")
	label.Name = "RadarImage"
	label.Parent = gui
	var ui *rbxapi.ImageLabel
	_ = ui

	okGui, errGui := rbx.PCall(func() {
		label.SetAttribute("Note", "Driven by roblox-go EditableImage")
		var lblAny any = label
		lbl := lblAny.(*rbxapi.ImageLabel)
		lbl.Position = rbx.NewUDim2(0, 20, 0, 20)
		lbl.Size = rbx.NewUDim2(0, canvasSize, 0, canvasSize)
		lbl.ImageContent = rbx.ContentFromObject(img).(string)
	})
	if !okGui {
		rbx.Warn("Failed to mount RadarImage:", errGui)
	}

	fmt.Println("Initialized EditableImage radar canvas:", canvasSize, "x", canvasSize)

	rs := rbx.RunService()
	rs.RenderStepped.Connect(func(dt float64) {
		radar.ClearAndDrawRings()
		radar.DrawSweep(dt)
	})
}
