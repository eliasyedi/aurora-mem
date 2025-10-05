package core

import (
	"testing"
	"time"
)


func TestAdd(t *testing.T){



	store:= NewStore()


	for i:= 100 ; i< 100 ; i++{
		store.Add(time.Duration(i)*time.Millisecond,i)
	}

}

