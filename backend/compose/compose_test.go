package compose

import (
	"context"
	"image"
	_ "image/jpeg"
	"os"
	"testing"
)

func TestRenderSample(t *testing.T) {
	src := os.Getenv("COMPOSE_SAMPLE")
	if src == "" {
		t.Skip("set COMPOSE_SAMPLE to a screenshot to render a preview")
	}
	f, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	crop := [4]int{0, 786, 210, 866}
	out, err := Render(context.Background(), img, Spec{
		Target: [4]int{72, 820, 112, 834}, Crop: &crop,
		Big: "4,3 W", Line1: "listrik Mac mini\npas lagi kerja", Line2: "diremote dari HP,\nAI-nya lagi ngoding", Label: "1 / 3",
		Enhance: true,
	}, Enhancer{Bin: os.Getenv("REALESRGAN_BIN")})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("COMPOSE_OUT"), out, 0o644); err != nil {
		t.Fatal(err)
	}
}
