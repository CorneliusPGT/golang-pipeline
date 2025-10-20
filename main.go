package main

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
)

type User struct {
	ID   int
	Mail string
}

type MsgData struct {
	ID      int
	HasSpam bool
}

func GetUsers(email string) (User, error) {
	users := map[string]int{
		"batman@mail.ru":       1,
		"bruce.wayne@mail.ru":  1,
		"spiderman@mail.ru":    2,
		"peter.parker@mail.ru": 2,
		"mrk@mail.ru":          3,
		"darksoul@mail.ru":     4,
		"kakha@mail.ru":        5,
		"karokoz@mail.ru":      5,
	}
	time.Sleep(time.Second * 1)
	v, ok := users[email]
	if ok {
		return User{Mail: email, ID: v}, nil
	} else {
		return User{}, errors.New("Сирии погиб")
	}
}

func GetMessages(users []User) ([]int, error) {
	if len(users) == 0 {
		return nil, errors.New("пустой батч пользователей")
	}
	msgID := []int{}
	messages := map[int][]int{
		1: {1, 2, 3, 4, 5},
		2: {6, 0},
		3: {9, 7, 8},
		4: {10, 20, 22},
		5: {11, 12, 14, 15, 17},
	}
	time.Sleep(1 * time.Second)
	for _, v := range users {
		msgID = append(msgID, messages[v.ID]...)
	}
	return msgID, nil
}

func HasSpam(id int) (bool, error) {
	time.Sleep(100 * time.Millisecond)
	return id%2 == 0, nil
}

func SelectUsers(in, out chan interface{}) chan interface{} {
	mu := sync.Mutex{}
	wg := sync.WaitGroup{}
	seen := make(map[int]struct{})
	for v := range in {
		wg.Add(1)
		go func(v string) {
			defer wg.Done()
			temp, err := GetUsers(v)
			if err == nil {
				mu.Lock()
				if _, is := seen[temp.ID]; !is {
					out <- temp
					seen[temp.ID] = struct{}{}
				}
				mu.Unlock()

			}
		}(v.(string))
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func SelectMessages(in, out chan interface{}) chan interface{} {
	wg := sync.WaitGroup{}
	batch := []User{}
	for v := range in {
		user := v.(User)
		batch = append(batch, user)
		if len(batch) == 2 {
			b := make([]User, len(batch))
			copy(b, batch)
			wg.Add(1)
			go func(b []User) {
				defer wg.Done()
				msgs, err := GetMessages(b)
				if err == nil {
					for _, m := range msgs {
						out <- m
					}

				}

			}(b)
			batch = []User{}
		}

	}

	if len(batch) > 0 {
		b := make([]User, len(batch))
		copy(b, batch)
		wg.Add(1)
		go func(b []User) {
			defer wg.Done()
			msgs, err := GetMessages(b)
			if err == nil {
				for _, m := range msgs {
					out <- m
				}
			}
		}(b)
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func CheckSpam(in, out chan interface{}) chan interface{} {
	wg := sync.WaitGroup{}
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				spam, err := HasSpam(v.(int))
				if err == nil {
					out <- MsgData{ID: v.(int), HasSpam: spam}
				}
			}

		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func CombineResults(in, out chan interface{}) chan interface{} {
	go func() {
		for s := range in {
			msg := s.(MsgData)
			newS := strconv.FormatBool(msg.HasSpam) + " " + strconv.Itoa(msg.ID)
			out <- newS
		}
		close(out)
	}()

	return out
}

func RunPipeline(emails []string) chan interface{} {
	chEmails := make(chan interface{})
	go func() {
		for _, e := range emails {
			chEmails <- e
		}
		close(chEmails)
	}()
	return CombineResults(CheckSpam(SelectMessages(SelectUsers(chEmails, make(chan interface{})), make(chan interface{})), make(chan interface{})), make(chan interface{}))
}

func main() {
	emails := []string{"batman@mail.ru", "spiderman@mail.ru", "bruce.wayne@mail.ru"}
	out := RunPipeline(emails)
	for v := range out {
		fmt.Println(v)
	}
}
