package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Estrutura da conta bancária
type Conta struct {
	Titular string
	Saldo   float64
}

// Função para depositar dinheiro
func (c *Conta) Depositar(valor float64) error {
	if valor <= 0 {
		return fmt.Errorf("valor de depósito inválido: %.2f. O valor deve ser positivo", valor)
	}
	
	c.Saldo += valor
	fmt.Printf("Depósito de R$ %.2f realizado com sucesso!\n", valor)
	return nil
}

// Função para sacar dinheiro
func (c *Conta) Sacar(valor float64) error {
	if valor <= 0 {
		return fmt.Errorf("valor de saque inválido: %.2f. O valor deve ser positivo", valor)
	}
	
	if valor > c.Saldo {
		return fmt.Errorf("saldo insuficiente. Saldo atual: R$ %.2f, Saque solicitado: R$ %.2f", c.Saldo, valor)
	}
	
	c.Saldo -= valor
	fmt.Printf("Saque de R$ %.2f realizado com sucesso!\n", valor)
	return nil
}

// Função para exibir o saldo
func (c *Conta) ExibirSaldo() {
	fmt.Printf("Saldo atual de %s: R$ %.2f\n", c.Titular, c.Saldo)
}

func cadastrarNome() string {
	reader := bufio.NewReader(os.Stdin)
	
	fmt.Println("=== GoBank - Sistema de Saldos Bancários ===")
	fmt.Println("Modernizando seu sistema bancário\n")
	
	fmt.Print("Por favor, digite seu nome para cadastro: ")
	nome, _ := reader.ReadString('\n')
	nome = strings.TrimSpace(nome)
	
	// Validar se o nome não está vazio
	for nome == "" {
		fmt.Print("Nome não pode estar vazio. Digite novamente: ")
		nome, _ = reader.ReadString('\n')
		nome = strings.TrimSpace(nome)
	}
	
	fmt.Printf("\nBem-vindo ao GoBank, %s!\n", nome)
	fmt.Println("Sua conta foi criada com sucesso!")
	
	return nome
}

func main() {
	// Cadastrar o nome do usuário
	nome := cadastrarNome()
	
	// Criando uma nova conta com saldo inicial zero
	conta := Conta{
		Titular: nome,
		Saldo:   0.00,
	}
	
	fmt.Printf("\nSaldo inicial: R$ %.2f\n", conta.Saldo)
	
	// Menu interativo
	for {
		fmt.Println("\n=== MENU PRINCIPAL ===")
		fmt.Println("1 - Depositar")
		fmt.Println("2 - Sacar")
		fmt.Println("3 - Ver Saldo")
		fmt.Println("4 - Sair")
		
		var opcao int
		fmt.Print("Escolha uma opção: ")
		fmt.Scan(&opcao)
		
		switch opcao {
		case 1:
			var valor float64
			fmt.Print("Digite o valor para depósito: R$ ")
			fmt.Scan(&valor)
			
			err := conta.Depositar(valor)
			if err != nil {
				fmt.Printf("Erro: %v\n", err)
			}
			
		case 2:
			var valor float64
			fmt.Print("Digite o valor para saque: R$ ")
			fmt.Scan(&valor)
			
			err := conta.Sacar(valor)
			if err != nil {
				fmt.Printf("Erro: %v\n", err)
			}
			
		case 3:
			conta.ExibirSaldo()
			
		case 4:
			fmt.Printf("\nObrigado por usar o GoBank, %s!\n", conta.Titular)
			fmt.Println("Volte sempre!")
			os.Exit(0)
			
		default:
			fmt.Println("Opção inválida! Tente novamente.")
		}
	}
}