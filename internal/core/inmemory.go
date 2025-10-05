package core

import (
	"errors"
	"log"
	"sync"
	"time"

	atw "github.com/eliasyedi/aurora-time-wheel/pkg"
	"github.com/google/uuid"
)

type record struct {
	id uuid.UUID
	data any
	ttl time.Duration 
	insertTime time.Time
}


//just  simple for  now... and posibly forever
type Store struct{
	holder *sync.Map
	timeWheel *atw.TimeWheel
}
	
func NewStore() Store{

	store := &Store{
		holder: &sync.Map{},
	}
	store.timeWheel = atw.NewTimeWheel(atw.Config(atw.WithHandler(store.expiredRecordHandler)))
	return *store

}




//Adds data to store with especified duration or ttl
func (s *Store) Add(ttl time.Duration, data any) error{

	id := uuid.New()
	item := &record{
		id: id,
		data: data,
		ttl:  ttl,
	}



	//todo maybe change to other
	s.holder.Store(id, item)
	item.insertTime = time.Now()
	s.timeWheel.Add(item.insertTime.Add(ttl), id)
	return nil
}





//Returns the remaining time to live of especified record or error
func (s *Store) Ttl(id uuid.UUID) (time.Duration,error){

	v,ok := s.holder.Load(id)
	if !ok {
		return 0,errors.New("Error getting the value")
	}
	r,ok := v.(record)
	if !ok {
		log.Println("!!ERROR casting!!")
		return 0,errors.New("Error casting the value")
	}
	return time.Now().Sub(r.insertTime),nil 
}


//Deletes from store
func (s *Store) Delete(id uuid.UUID){
	s.holder.Delete(id)
}

	
//handler for expire key events 
func (s *Store) expiredRecordHandler(id uuid.UUID){
	s.holder.Delete(id)
}
