```go
package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// fmt = paquete para imprimir en consola
// import = importa un paquete
//
// func main() = funcion principal del programa
//
// func main() {
// 	fmt.Println("Hola Mundo, Soy Akumi")
// }

// ============================================================
// TIPOS DE DATOS
// ============================================================

// bool = true o false | flags o condicionales | false
// string = cadena de caracteres | texto | "Hola Mundo"
// int, int8, int16, int32, int64 | enteros con distinto tamaño | 0
// uint, uint8, uint16, uint32, uint64 | enteros sin signo | no acepta negativos
// float32, float64 | numeros con punto decimal | distinta precision
// byte = alias de uint8 | datos binarios
// rune = alias de int32 | representar caracteres Unicode
// complex64, complex128 | numeros con parte real e imaginaria | 0 + 0i

// ============================================================
// ARRAYS Y SLICES
// ============================================================

// array = tamaño fijo
// slice = tamaño variable
// len = cantidad de elementos
// cap = capacidad actual del slice

func ejemploArraysYSlices() {

	arrayFijo := [3]int{1, 2, 3}

	sliceVariable := []int{4, 5, 6}
	sliceVariable = append(sliceVariable, 7)

	fmt.Println("Array:", arrayFijo)
	fmt.Println("Slice:", sliceVariable)
	fmt.Println("Longitud:", len(sliceVariable))
	fmt.Println("Capacidad:", cap(sliceVariable))
}

// ============================================================
// MAPAS
// ============================================================

// map = estructura de datos de clave y valor

func ejemploMapas() {

	diccionario := map[string]int{
		"clave1": 1,
		"clave2": 2,
	}

	fmt.Println("Mapa:", diccionario)
}

// ============================================================
// STRUCTS
// ============================================================

// struct = estructura que permite agrupar diferentes datos

type Persona struct {
	Nombre string
	Edad   int
}

func ejemploStruct() {

	persona := Persona{
		Nombre: "Akumi",
		Edad:   21,
	}

	fmt.Println("Persona:", persona)
}

// ============================================================
// CONDICIONALES
// ============================================================

// if = ejecuta codigo si la condicion es verdadera

func ejemploCondicional() {

	edad := 20

	if edad < 18 {
		fmt.Println("Sos menor de edad")
	} else {
		fmt.Println("Sos mayor flaco")
	}
}

// ============================================================
// BUCLE CLASSIC
// ============================================================

// for = bucle principal de Go
// tambien puede funcionar como un while

func ejemploFor() {

	for i := 0; i < 5; i++ {
		fmt.Printf("Iteracion: %d\n", i)
	}
}

// ============================================================
// BUCLE TIPO WHILE
// ============================================================

// Go no tiene while
// se utiliza for con una condicion

func ejemploWhile() {

	n := 0

	for n < 3 {
		fmt.Printf("Iteracion: %d\n", n)
		n++
	}
}

// ============================================================
// BUCLE INFINITO
// ============================================================

// for sin condicion = bucle infinito
// break = rompe el bucle
// continue = salta a la siguiente iteracion

func ejemploBucleInfinito() {

	n := 0

	for {
		n++

		if n == 5 {
			continue
		}

		fmt.Printf("n en bucle infinito: %d\n", n)

		if n >= 7 {
			break
		}
	}
}

// ============================================================
// RANGE
// ============================================================

// range = recorre arrays, slices, maps, strings, etc.

func ejemploRange() {

	slice := []string{"uno", "dos", "tres"}

	for index, value := range slice {
		fmt.Printf("Indice: %d, valor: %s\n", index, value)
	}
}

// ============================================================
// SWITCH
// ============================================================

// switch = permite evaluar diferentes casos

func ejemploSwitch() {

	valor := 2

	switch valor {
	case 1:
		fmt.Println("Es 1")

	case 2:
		fmt.Println("Es 2")

	default:
		fmt.Println("No es 1 ni 2")
	}
}

// ============================================================
// FUNCIONES
// ============================================================

// funcion clasica
// recibe dos enteros y devuelve un entero

func suma(a, b int) int {
	return a + b
}

// ============================================================
// FUNCIONES CON MULTIPLES RETORNOS
// ============================================================

// Go puede devolver mas de un valor
// error = representa un error
// nil = ausencia de valor

func dividir(a, b float64) (float64, error) {

	if b == 0 {
		return 0, errors.New("no se puede dividir por 0")
	}

	cociente := a / b

	return cociente, nil
}

// ============================================================
// FUNCIONES CON ARGUMENTOS VARIABLES
// ============================================================

// ...string = cantidad variable de strings

func imprimirNombre(nombres ...string) {

	for _, nombre := range nombres {
		fmt.Println(nombre)
	}
}

// ============================================================
// CLOSURES
// ============================================================

// closure = funcion que recuerda variables de su entorno

var a = 0

func contador() func() int {

	c := 0

	return func() int {
		c++
		return c + a
	}
}

// ============================================================
// METODOS
// ============================================================

// struct
type Rectangulo struct {
	Ancho float64
	Alto  float64
}

// metodo = funcion asociada a un tipo

func (r Rectangulo) Area() float64 {
	return r.Ancho * r.Alto
}

// ============================================================
// PUNTEROS
// ============================================================

// * = trabajar con el valor apuntado
// & = obtener la direccion de memoria
// Go pasa los argumentos por valor
// un puntero permite modificar el valor original

func incrementar(numero *int) {

	*numero++
}

func ejemploPunteros() {

	valor := 10

	fmt.Println("Valor antes:", valor)

	// & = obtiene la direccion de memoria de valor
	incrementar(&valor)

	fmt.Println("Valor despues:", valor)
}

// ============================================================
// NEW
// ============================================================

// new() = crea espacio para un valor y devuelve un puntero
// el valor comienza con su valor cero

func ejemploNew() {

	puntero := new(int)

	fmt.Println("Valor inicial con new:", *puntero)

	*puntero = 20

	fmt.Println("Valor despues con new:", *puntero)
}

// ============================================================
// INTERFACES
// ============================================================

// las interfaces no se implementan manualmente
// un tipo cumple una interfaz si tiene sus metodos

type Forma interface {
	Area() float64
}

type Circulo struct {
	Radio float64
}

func (c Circulo) Area() float64 {

	return math.Pi * c.Radio * c.Radio
}

func imprimirArea(f Forma) {

	fmt.Printf("El area es: %.2f\n", f.Area())
}

// ============================================================
// GOROUTINES
// ============================================================

// go = ejecuta una funcion en una goroutine
// goroutine = unidad ligera de ejecucion
// permite ejecutar tareas concurrentemente

func decirHola(canal chan<- string) {

	time.Sleep(1 * time.Second)

	canal <- "Hola desde la GoRoutine"
}

// ============================================================
// CHANNELS
// ============================================================

// channel = permite comunicar goroutines
// chan<- = solo puede enviar datos
// <-chan = solo puede recibir datos

func imprimirMensaje(canal <-chan string) {

	fmt.Println("Esperando mensaje...")

	msg := <-canal

	fmt.Println(msg)
}

// ============================================================
// CHANNELS + GOROUTINES
// ============================================================

func ejemploChannels() {

	canal := make(chan string)

	go decirHola(canal)

	imprimirMensaje(canal)
}

// ============================================================
// CHANNEL + RANGE
// ============================================================

// close = cierra el channel
// range = recibe valores hasta que el channel se cierre

func ejemploChannelRange() {

	canal := make(chan int)

	go func() {

		for i := 0; i < 5; i++ {
			canal <- i
		}

		close(canal)

	}()

	for num := range canal {
		fmt.Println("Numero recibido:", num)
	}
}

// ============================================================
// MUTEX
// ============================================================

// mutex = controla el acceso a un recurso compartido
// Lock = bloquea el recurso para escribir
// Unlock = libera el recurso
// RLock = permite lectura
// RUnlock = libera la lectura

func ejemploMutex() {

	var contador int

	var mu sync.RWMutex

	// Writer | escritor
	go func() {

		for i := 0; i < 5; i++ {

			mu.Lock()

			contador++

			mu.Unlock()

			time.Sleep(100 * time.Millisecond)
		}

	}()

	// Reader | lector
	for i := 0; i < 3; i++ {

		go func(id int) {

			for j := 0; j < 5; j++ {

				mu.RLock()

				fmt.Printf(
					"Leyendo desde la goroutine %d: %d\n",
					id,
					contador,
				)

				mu.RUnlock()

				time.Sleep(100 * time.Millisecond)
			}

		}(i)
	}

	time.Sleep(2 * time.Second)
}

// ============================================================
// MAIN
// ============================================================

func main() {

	// Numeros
	entero := 10
	decimal := 3.14

	sumaResultado := entero + int(decimal)

	// Texto
	mensaje := "hola, "

	concatenado := mensaje + "Akumi"

	enMayuscula := strings.ToUpper(concatenado)

	// Booleanos
	esVerdadero := true

	// Array
	arrayFijo := [3]int{1, 2, 3}

	// Slice
	sliceVariable := []int{4, 5, 6}
	sliceVariable = append(sliceVariable, 7)

	// Map
	diccionario := map[string]int{
		"clave1": 1,
		"clave2": 2,
	}

	// Struct
	persona := Persona{
		Nombre: "Akumi",
		Edad:   21,
	}

	// Imprimir resultados
	fmt.Println("Suma:", sumaResultado)
	fmt.Println("Mensaje:", enMayuscula)
	fmt.Println("Array:", arrayFijo)
	fmt.Println("Slice:", sliceVariable)
	fmt.Println("Mapa:", diccionario)
	fmt.Println("Struct:", persona)
	fmt.Println("Booleano:", esVerdadero)

	// Defer
	// defer = ejecuta esta funcion al terminar la funcion actual
	defer fmt.Println("FIN")

	// Funciones
	resultado := suma(10, 5)
	fmt.Println("Resultado de suma:", resultado)

	// Funcion con error
	cociente, err := dividir(10, 3)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Cociente:", cociente)

	// Argumentos variables
	imprimirNombre("Akumi", "Nicolas", "Juan")

	// Closure
	cont := contador()

	fmt.Println("Contador:", cont())
	fmt.Println("Contador:", cont())
	fmt.Println("Contador:", cont())
	fmt.Println("Contador:", cont())

	// Metodo
	rect := Rectangulo{
		Ancho: 10,
		Alto:  5,
	}

	fmt.Println("Area del rectangulo:", rect.Area())

	// Punteros
	ejemploPunteros()

	// new()
	ejemploNew()

	// Interface
	c := Circulo{
		Radio: 5,
	}

	imprimirArea(c)

	// Goroutine + Channel
	ejemploChannels()

	// Channel + Range
	ejemploChannelRange()

	// Mutex
	ejemploMutex()
}
```
