package image

import "fmt"

// Tree represents a parsed SVG document tree (corresponds to usvg::Tree).
type Tree struct {
	width  float64
	height float64
}

// SvgImageInner holds the internal representation of an SvgImage.
type SvgImageInner struct {
	Data     Bytes
	Width    float64
	Height   float64
	FontHash [2]uint64
	Tree     Tree
}

type SvgImage struct {
	Field0 SvgImageInner
}

func (r SvgImage) New(data Bytes) (SvgImage, error) {
	tree, err := treeFromData(data, baseOptions())
	if err != nil {
		return SvgImage{}, formatUsvgError(err)
	}
	size := treeSize(tree)
	return SvgImage{
		Field0: SvgImageInner{
			Data:   data,
			Width:  size.x,
			Height: size.y,
			Tree:   tree,
		},
	}, nil
}

func (r SvgImage) WithFontsImages(data Bytes, world Tracked, families []string, svgFile *FileId) (SvgImage, error) {
	fontRes := newFontResolver(world, families)
	imageRes := newImageResolver(world, svgFile)

	opts := baseOptions()
	opts.fontResolver = fontRes
	opts.imageResolver = imageRes

	tree, err := treeFromData(data, opts)
	if err != nil {
		return SvgImage{}, formatUsvgError(err)
	}

	if imageRes.err != nil {
		return SvgImage{}, imageRes.err
	}

	fontHash := fontRes.finish()
	size := treeSize(tree)

	return SvgImage{
		Field0: SvgImageInner{
			Data:     data,
			Width:    size.x,
			Height:   size.y,
			FontHash: fontHash,
			Tree:     tree,
		},
	}, nil
}

func (r SvgImage) Data() Bytes {
	return r.Field0.Data
}

func (r SvgImage) Width() float64 {
	return r.Field0.Width
}

func (r SvgImage) Height() float64 {
	return r.Field0.Height
}

func (r SvgImage) Tree() Tree {
	return r.Field0.Tree
}

// svgSize holds 2D dimensions for an SVG tree.
type svgSize struct {
	x float64
	y float64
}

// svgOptions represents SVG parsing options (corresponds to usvg::Options).
type svgOptions struct {
	fontFamily    string
	fontResolver  *fontResolver
	imageResolver *imageResolver
}

// baseOptions returns the default SVG parsing options.
// Disables usvg's default "Times New Roman" font family and overrides
// resource loading defaults.
func baseOptions() svgOptions {
	return svgOptions{
		fontFamily: "",
	}
}

// treeSize extracts the pixel dimensions from an SVG tree.
func treeSize(tree Tree) svgSize {
	return svgSize{x: tree.width, y: tree.height}
}

// treeFromData parses SVG data into a Tree using the given options.
// This requires an SVG parsing library equivalent to usvg.
func treeFromData(data Bytes, opts svgOptions) (Tree, error) {
	_ = data
	_ = opts
	return Tree{}, fmt.Errorf("not yet implemented: SVG parsing requires usvg equivalent")
}

// formatUsvgError formats an SVG parsing error for user display.
func formatUsvgError(err error) error {
	return fmt.Errorf("failed to parse SVG: %w", err)
}

// fontResolver provides Typst's fonts during SVG parsing.
// Corresponds to the Rust FontResolver struct which maps between
// Typst font indices and fontdb IDs.
type fontResolver struct {
	world    Tracked
	families []string
	toID     map[int]interface{}
	fromID   map[interface{}]interface{}
	hasher   uint64
}

func newFontResolver(world Tracked, families []string) *fontResolver {
	return &fontResolver{
		world:    world,
		families: families,
		toID:     make(map[int]interface{}),
		fromID:   make(map[interface{}]interface{}),
	}
}

// finish returns a hash of all fonts used during SVG parsing.
func (fr *fontResolver) finish() [2]uint64 {
	return [2]uint64{fr.hasher, 0}
}

// imageResolver resolves linked images referenced in an SVG.
// Linked SVG images from within an SVG are not supported yet.
type imageResolver struct {
	world   Tracked
	svgFile *FileId
	err     error
}

func newImageResolver(world Tracked, svgFile *FileId) *imageResolver {
	return &imageResolver{
		world:   world,
		svgFile: svgFile,
	}
}

// load attempts to load a linked image from the given href.
// Returns nil if a previous image caused an error or if loading fails.
// Only the first error is retained.
func (ir *imageResolver) load(href string) error {
	if ir.err != nil {
		return ir.err
	}
	if err := ir.loadOrError(href); err != nil {
		ir.err = fmt.Errorf("failed to load linked image %s in SVG: %w", href, err)
		return ir.err
	}
	return nil
}

// loadOrError attempts to load a linked image, performing validation
// on the href before attempting to resolve it.
func (ir *imageResolver) loadOrError(href string) error {
	// Strip "file://" prefix if present.
	if len(href) > 7 && href[:7] == "file://" {
		href = href[7:]
	}

	// Reject absolute paths.
	if len(href) > 0 && href[0] == '/' {
		return fmt.Errorf("absolute paths are not allowed")
	}

	// Reject URLs with schemes.
	for i, c := range href {
		if c == ':' && i+2 < len(href) && href[i+1] == '/' && href[i+2] == '/' {
			scheme := href[:i]
			isValidScheme := true
			for _, sc := range scheme {
				if !((sc >= 'a' && sc <= 'z') || (sc >= 'A' && sc <= 'Z') ||
					(sc >= '0' && sc <= '9') || sc == '+' || sc == '-' || sc == '.') {
					isValidScheme = false
					break
				}
			}
			if isValidScheme {
				return fmt.Errorf("URLs are not allowed")
			}
			break
		}
	}

	// Resolving the path and loading the image requires World access
	// and format detection infrastructure.
	return fmt.Errorf("not yet implemented: image loading requires World file access")
}
