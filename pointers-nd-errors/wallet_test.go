package wallet

import "testing"

func TestWallet(t *testing.T) {
	t.Run("deposit", func(t *testing.T) {
		wallet := Wallet{}
		wallet.Deposit(10)
		want := Bitcoin(10)
		assertBalance(t,wallet,want)		
	})
	t.Run("withdraw with funds",func(t *testing.T){
       wallet := Wallet{balance:20}
	   wallet.Withdraw(10)
	   want := Bitcoin(10)
	   assertBalance(t,wallet,want)
	})
	t.Run("withdraw insufficient funds",func(t *testing.T) {
		startingBalance := Bitcoin(20)
		wallet := Wallet{startingBalance}
		err := wallet.Withdraw(Bitcoin(100))
		assertNoError(t,err)
		assertError(t,err,ErrInsufficientFunds)
		assertBalance(t,wallet,startingBalance)
	})
}



func assertBalance(t testing.TB,wallet Wallet,want Bitcoin){
		t.Helper()
		got := wallet.Balance()
		if got != want {
			t.Errorf("got %s want %s",got,want)
		}
	}
	

	func assertError(t testing.TB,got,want error){
		t.Helper()
		if got == nil {
			t.Fatal("wanted an error but didn't get one")
		}
		if got!=want {
           t.Errorf("got %q, want %q",got,want)
		}
	}
	func assertNoError(t *testing.T,got error){
		t.Helper()
		if got != nil {
			t.Fatal("got an error but didn't want one")
		}
	}