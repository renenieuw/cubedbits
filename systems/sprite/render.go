package spritesystem

import (
	"image"
	"log/slog"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	ecs "github.com/mlange-42/ark/ecs"
	c "github.com/renenieuw/cubedbits/components"
	m "github.com/renenieuw/cubedbits/math"
	"github.com/renenieuw/cubedbits/resources"
)

func RenderSpriteSystem(world *ecs.World, screen *ebiten.Image) {
	logger := slog.Default().With("Context","Engine.Draw.SpriteSystem")
	logger.Debug("Rendering")

	var tex = resources.Default()

	filter := ecs.NewFilter1[c.SpriteRender](world)

	query := filter.Query()
	for query.Next() {
		sr := query.Get()
		if(sr.RenderToTexture == "") {
			drawImageWithWrap(screen, sr)
		} else {

			tex := tex.Textures[sr.RenderToTexture]
			drawImageWithWrap(tex, sr)
		}
	}
}

// Draw sprite with texture wrapping.
// Image is tiled when texture coordinates are greater than image size.
func drawImageWithWrap(screen *ebiten.Image, spriteRender *c.SpriteRender) {
	sprite := spriteRender.SpriteSheet.Sprites[spriteRender.SpriteGroup][spriteRender.SpriteNumber]
	texture := spriteRender.SpriteSheet.Texture
	textureWidth, textureHeight := texture.Image.Size()

//	log.Printf("drawing sprite %d (%dx%d) %s\n", spriteRender.SpriteNumber, sprite.Width, sprite.Height, sprite.Name)


	startX := int(math.Floor(float64(sprite.X) / float64(textureWidth)))
	startY := int(math.Floor(float64(sprite.Y) / float64(textureHeight)))

	stopX := int(math.Ceil(float64(sprite.X+sprite.Width) / float64(textureWidth)))
	stopY := int(math.Ceil(float64(sprite.Y+sprite.Height) / float64(textureHeight)))

	currentX := 0
	for indX := startX; indX < stopX; indX++ {
		left := m.Max(0, sprite.X-indX*textureWidth)
		right := m.Min(textureWidth, sprite.X+sprite.Width-indX*textureWidth)

		currentY := 0
		for indY := startY; indY < stopY; indY++ {
			top := m.Max(0, sprite.Y-indY*textureHeight)
			bottom := m.Min(textureHeight, sprite.Y+sprite.Height-indY*textureHeight)

			op := spriteRender.Options
			op.GeoM.Translate(float64(currentX), float64(currentY))
			screen.DrawImage(texture.Image.SubImage(image.Rect(left, top, right, bottom)).(*ebiten.Image), &op)

			currentY += bottom - top
		}
		currentX += right - left
	}
}
