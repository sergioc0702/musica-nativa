// Package audio reproduce archivos locales y entrega el sonido a Windows.
//
// Para seguir una canción, empieza en AudioPlayer.Play (audio.go).
// El decodificador (decoder.go) convierte el archivo en muestras de sonido.
// El búfer circular (pcm_ring.go) las conserva hasta que el dispositivo
// configurado en output.go pide otro bloque. Entonces render (render.go)
// aplica el ecualizador y el volumen, y avanza la posición de reproducción.
//
// Cada cambio de pista invalida la generación anterior del búfer. Así, aunque
// el decodificador anterior tarde en detenerse, sus muestras no se mezclan
// con las de la nueva canción.
package audio
