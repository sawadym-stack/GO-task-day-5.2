package main

import (
	"fmt"
	"time"
)

func producer(ch chan int){
	for i:=1;i<=5;i++{
		fmt.Println("produced:",i)
		ch<-i
	}
	close(ch)
}
func consumer(ch chan int){
	for value:= range ch{
		fmt.Println("consumed:",value)
		time.Sleep(time.Second)
	}
}

func main(){
	ch:=make(chan int, 3)

	go producer(ch)
	consumer(ch)
    //  ch:=make(chan int)

    //  go func ()  {
	// 		 ch<-10
	//  }()
    //  value:=<-ch
	//  fmt.Println(value)
}

