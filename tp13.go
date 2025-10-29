package main


import "fmt"
//ini merupaken tes saja
// halo gess

const NMAX int = 99

type tabInt [NMAX]int

func main(){
	var data tabInt
	var nData int
	
	fmt.Scan(&nData)
	bacaData(&data,nData)
	cetakData(data,nData)
	SelectionSort(&data,nData)
	cetakData(data,nData)
	
}

func SelectionSort(A *tabInt, n int){
	var i,idx,pass int
	var temp int
	
	pass = 1
	for pass < n {
		idx = pass -1
		i = pass
		for  i < n {
			if A[i] > A[idx] {
				idx = i
			}
			i = i + 1
	}
	temp = A[pass-1]
	A[pass-1] = A[idx]
	A[idx] = temp
	pass = pass + 1
	}
}

func bacaData(A *tabInt,n int){
	var i int
	
	for i = 0 ; i < n ; i++ {
		fmt.Scan(&A[i])
	}
	
}

func cetakData(A tabInt, n int){
	var i int
	for i = 0 ; i < n ; i++ {
		fmt.Print(A[i])
	}
	fmt.Println()
	
	

}

