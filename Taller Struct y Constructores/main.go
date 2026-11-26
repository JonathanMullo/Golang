package main

import (
	"fmt"
	"strconv"
)

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	idStr := strconv.Itoa(p.ID)
	precioStr := strconv.FormatFloat(p.Precio, 'f', 2, 64)
	cantStr := strconv.Itoa(p.Cantidad)
	return "ID: " + idStr + " | " + p.Nombre + " | $" + precioStr + " | Stock: " + cantStr
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	garantiaStr := strconv.Itoa(e.GarantiaMeses)
	return e.ProductoBase.MostrarInfo() + " | Garantia: " + garantiaStr + " meses"
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return a.ProductoBase.MostrarInfo() + " | Expira: " + a.FechaExpiracion
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{ProductoBase{id, nombre, precio, cantidad}, garantia}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{ProductoBase{id, nombre, precio, cantidad}, fechaExp}
}

type Inventario struct {
	productos []InformacionProducto
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.productos = append(inv.productos, p)
}

func (inv Inventario) ListarProductos() {
	for _, p := range inv.productos {
		fmt.Println(p.MostrarInfo())
	}
}

func main() {
	tienda := Inventario{}
	tienda.AgregarProducto(NuevoProductoElectronico(1, "Laptop", 1200, 5, 24))
	tienda.AgregarProducto(NuevoProductoAlimento(2, "Leche", 1.8, 20, "2026-12-15"))
	tienda.ListarProductos()
}