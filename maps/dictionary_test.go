package dictionary

import "testing"

func TestSearch(t *testing.T){
	t.Run("known word",func(t *testing.T) {

		dictionary := Dictionary{"test":"this is just a test"}
		
		got,_ := dictionary.Search("test")
		want := "this is just a test"
	
		assertString(t,got,want)
	})

	t.Run("unknown word",func(t *testing.T) {
		dictionary := Dictionary{"test":"this is just a test"}
		_,err := dictionary.Search("unknown")
		want := ErrNotFound.Error()
		if err == nil {
			t.Fatal("expected to get an error")
		}
		assertString(t,err.Error(),want)
	})
}
func TestAdd(t *testing.T){
	t.Run("new word",func(t *testing.T){
		dictionary := Dictionary{}
		key := "hello"
		value := "Hello guys I am from 'hello'"
		err := dictionary.Add(key,value)
		assertError(t,err,nil)
		assertDefinition(t,dictionary,key,value)
	})
	t.Run("known word",func(t *testing.T) {
		word := "test"
		definition:= "this is just a test"
		dictionary := Dictionary{word:definition}
		err := dictionary.Add(word,"new test")
		assertError(t,err,ErrExistingWord)
	})
}
func TestUpdate(t *testing.T){
	t.Run("existing word",func(t *testing.T){
		word := "test"
		definition := "this is just a test"
		dictionary := Dictionary{word:definition}
		newDefinition := "new definition"
		err := dictionary.Update(word,newDefinition)
		assertError(t,err,nil)
		assertDefinition(t,dictionary,word,newDefinition)
	})
	t.Run("new word",func(t *testing.T){
		word := "test"
		definition := "this is just a test"
		dictionary := Dictionary{}
		err := dictionary.Update(word,definition)
		assertError(t,err,ErrWordDoesNotExist)
	})
}

func TestDelete(t *testing.T){
	t.Run("existing word",func(t *testing.T){
		word := "test"
		defintion := "delete this test"
		dictionary := Dictionary{word:defintion}
		 err:=dictionary.Delete(word)
		 assertError(t,err,nil)
		 _,err = dictionary.Search(word)
		 assertError(t,err,ErrNotFound)
	})
	t.Run("new word",func(t *testing.T){
		word := "test"
		dictionary := Dictionary{}
		err := dictionary.Delete(word)
		assertError(t,err,ErrWordDoesNotExist)
	})
}
func assertString(t testing.TB,got,want string){
	t.Helper()
	if got != want {
			t.Errorf("got %q want %q",got,want)
	}
}
func assertError(t testing.TB,got,want error){
	t.Helper()
	if got != want {
		t.Fatalf("got %v want %v",got,want)
	}
}
func assertDefinition(t testing.TB,dictionary Dictionary,word,definition string){
	t.Helper()
	got,err := dictionary.Search(word)
	if err != nil {
		t.Fatal("should find added word:",err)
	}
	assertString(t,got,definition)
}