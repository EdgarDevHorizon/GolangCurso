package main

import "fmt"

func main() {
	//var arrayNome [tamanhoDoArray]tipoDeElemento;

	var arrayDeInteiros [4]int
	fmt.Println(arrayDeInteiros) //retorna [0 0 0 0] por não ter valores nos indices do array, mas ja tem definido o array

	arrayDeInteiros[0] = 1
	arrayDeInteiros[1] = 2 //toda a contagem de arrays é indices = sizeArray - 1, entao os indices são o tamanho do array - 1.
	arrayDeInteiros[2] = 3
	arrayDeInteiros[3] = 4
	fmt.Println(arrayDeInteiros) //retorna [1 2 3 4] por agora ter valores nos indices.
	/*
		Também dessa forma por declaração curta, criamos um array de strings

		Maranhão é país SIM.
	*/
	paises := [4]string{"Brasil", "Russia", "China", "Maranhão"}
	fmt.Println(paises)
	fmt.Println(paises[2]) //também é possivel pesquisar qual elemento está no indice tal, exemplo: qual string está no indice 2 == "China"

	/*
		Como Arrays são imutáveis (uma vez definido o tamanho ele será permanente), uma forma de alterarmos um array é fazendo uma cópia
		Caso eu queira mudar algum elemento do array.
		Segue exemplo:
	*/
	arrayOriginal := [4]int{1, 2, 3, 4}
	arrayDuplicado := arrayOriginal
	arrayDuplicado[1] = 5

	fmt.Println("Array original \n", arrayOriginal)   //aqui sai o primeiro array
	fmt.Println("Array Duplicado \n", arrayDuplicado) //o array duplicado e modificado
	/*
		Aqui é uma ITERAÇÃO, com o for, passeamos pelo array de inteiros.
		Ele fará um print de todos os elementos do array;
		a função len() traz o tamanho do array
		no curso da udemy eu pulei loops porque eu ja tinha aprendido com o curso do Boot.dev
		inclusive se quiserem acessar eles dão aula ate loops e condicionais, dai pra frente eh pago

	*/

	for i := 0; i < len(arrayDeInteiros); i++ {
		fmt.Println(arrayDeInteiros[i])
	}

	/*
		Chamamos isso de foreach, usamos mais essa iteração para percorrer arrays
		tambem da mesma forma do for tradicional (for i)

	*/
	for index, value := range arrayDeInteiros {
		fmt.Println("indice", index, "valor do indice ", value)
	}

	/*
		Agora vamos aos Arrays de Arrays, as matrizes.
		Na matemática vemos que as matrizes são um arranjo retangular de números
		ou outros objetos matemáticos com elementos, ou entradas organizados em linhas e colunas
		satisfazendo geralmente certas propriedades de adição e multiplicação.
		Por exemplo, denota uma matriz com 3 linhas e três colunas.
	*/

	var matrice = [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	fmt.Println(matrice)

	/*
	Em representação fica

	|1 2 3|
	|4 5 6|
	|7 8 9|

	matriz 3x3
	 */

}
