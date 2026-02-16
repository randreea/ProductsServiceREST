package main

import "net/http"
import "fmt"
import "strconv"

type Product struct {
	id int
	name string
	price float64
}

var products []Product

func main() {
	http.HandleFunc("/addProduct", addProduct)
	http.HandleFunc("/getProduct", getProduct)
	http.HandleFunc("/getProducts", getProducts)
	http.HandleFunc("/updateProduct", updateProduct)
	http.HandleFunc("/deleteProduct", deleteProduct)
	http.ListenAndServe(":8080", nil)
}

func addProduct(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	price, err := strconv.ParseFloat(r.URL.Query().Get("price"), 64)
	if err != nil {
		fmt.Fprintf(w, "Error parsing price: %v\n", err)
		return
	}
	id := len(products)
	products = append(products, Product{id: id, name: name, price: price})
	fmt.Fprintf(w, "Added product id %v with name %v and price %v\n", id, name, price)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		fmt.Fprintf(w, "Error parsing id: %v\n", err)
		return
	}
	if id < 0 || id >= len(products) {
		fmt.Fprintf(w, "Product with id %v does not exist\n", id)
		return
	}
	fmt.Fprintf(w, "Getting product %v\n", products[id])
}

func getProducts(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Getting products %v\n", products)
}

func updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		fmt.Fprintf(w, "Error parsing id: %v\n", err)
		return
	}
	if id < 0 || id >= len(products) {
		fmt.Fprintf(w, "Product with id %v does not exist\n", id)
		return
	}
	name := r.URL.Query().Get("name")
	price, err := strconv.ParseFloat(r.URL.Query().Get("price"), 64)
	if err != nil {
		fmt.Fprintf(w, "Error parsing price: %v\n", err)
		return
	}
	products[id] = Product{id: id, name: name, price: price}
	fmt.Fprintf(w, "Updated product with id %v\n", id)
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		fmt.Fprintf(w, "Error parsing id: %v\n", err)
		return
	}
	if id < 0 || id >= len(products) {
		fmt.Fprintf(w, "Product with id %v does not exist\n", id)
		return
	}

	fmt.Fprintf(w, "Deleted product with id %v\n", id)
}
