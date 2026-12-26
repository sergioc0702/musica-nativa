// Package animation centrally gates decorative motion.
package animation

// Allowed stops activity when hidden, paused, outside its scene, or reduced motion is requested.
func Allowed(visible, playing, scene, disabled bool) bool {
	return visible && playing && scene && !disabled
}
