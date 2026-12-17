package fonts

import (
	"os"

	"go.laravel.com/web"
)

// NOTE: SF Mono's license forbids bundling it, so the app serves the copy that
// ships inside the user's own Terminal.app; elsewhere this is a 404.
const sfMono = "/System/Applications/Utilities/Terminal.app/Contents/Resources/Fonts/SFMono-Terminal.ttf"

func HasSFMono() bool {
	_, err := os.Stat(sfMono)

	return err == nil
}

func SFMono(r *web.Request) *web.Response {
	return web.File(sfMono).WithHeader("Cache-Control", "private, max-age=604800")
}
