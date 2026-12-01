//go:build !unix

package main

// pas de SIGPIPE ici : l'ecriture rend simplement une erreur
func ignoreSigpipe() {}
