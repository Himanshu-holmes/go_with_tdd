package dictionary

type Dictionary map[string]string

type DictionaryErr string

func(e DictionaryErr)Error()string{
	return string(e)
}

const (
	ErrNotFound     = DictionaryErr("could not find the word you were looking for")
	ErrExistingWord = DictionaryErr("cannot add word because it already exists")
	ErrWordDoesNotExist = DictionaryErr("cannot perform operation on word because it does not exists")
)

func (d Dictionary) Search(word string) (string, error) {
	if value, ok := d[word]; ok {
		return value, nil
	}
	return "", ErrNotFound
}

func (d Dictionary) Add(word, definition string) error {
	_, err := d.Search(word)
	switch err {
	case ErrNotFound:
		d[word] = definition
	case nil:
		return ErrExistingWord
	default:
		return err
	}
	return nil
}

func (d Dictionary)Update(word string,newDefinition string)error{
	_,err := d.Search(word)

	switch err {
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil:
		d[word] = newDefinition
	default:
		return err
	}
		
	return nil
	
}

func (d Dictionary)Delete(word string)error{
	_,err := d.Search(word)
	switch err {
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil:
		delete(d,word)
	default:
		return err
	}
	return nil
}