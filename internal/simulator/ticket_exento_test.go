package simulator

// ticket_exento_test.go — Un ticket con un artículo gravado y uno exento sale
// completo.
//
// Es el caso que fallaba en la prueba de punta a punta: el renglón exento
// empezaba con el prefijo de impuesto «espacio», el parser lo recortaba y la
// impresora contestaba «Comando desconocido» a mitad de la factura. El
// documento quedaba abierto y sin número. Aquí se exige lo contrario: los dos
// renglones entran, el exento imprime su marca EX y el total los incluye.

import (
	"strconv"
	"strings"
	"testing"
)

func TestTicketConGravadoYExento(t *testing.T) {
	sim, err := CreateSimulator("tfhka", "", "")
	if err != nil {
		t.Fatalf("crear simulador: %v", err)
	}
	sim.ProcessCommand("S1")

	gravado := itemCmd("SAZON COMPLETO 500 G", 1, 20.00, "general")
	exento := itemCmd("CORTE DE RES", 2, 18.50, "exempt")
	if !strings.HasPrefix(exento, " ") {
		t.Fatalf("el renglón exento debe empezar con el prefijo de espacio, es %q", exento)
	}

	for _, cmd := range []string{gravado, exento} {
		resp := sim.ProcessCommand(cmd)
		if strings.HasPrefix(resp, "ERROR") {
			t.Fatalf("renglón %q rechazado: %s", cmd, resp)
		}
		if !strings.Contains(resp, "|Item|") {
			t.Fatalf("renglón %q no se registró como artículo: %s", cmd, resp)
		}
	}

	sim.ProcessCommand("3")
	sim.ProcessCommand("10057.00")
	cierre := sim.ProcessCommand("101")
	if strings.Contains(cierre, "ERROR") || !strings.Contains(cierre, "Factura") {
		t.Fatalf("el cierre no emitió la factura: %s", cierre)
	}

	// El ticket impreso: los dos renglones, el exento marcado y su base.
	id, err := strconv.Atoi(cierre[strings.LastIndex(cierre, "Impreso:")+len("Impreso:"):])
	if err != nil {
		t.Fatalf("no se pudo leer el número de impresión de %q: %v", cierre, err)
	}
	job, ok := sim.FindJob(id)
	if !ok {
		t.Fatalf("no existe el trabajo de impresión %d", id)
	}
	papel := strings.Join(job.Lines, "\n")

	// La descripción se corta al ancho del papel (17 caracteres), así que se
	// comprueba el renglón por su cantidad y el comienzo del nombre.
	for _, quiere := range []string{"1.000 SAZON COMPLETO", "2.000 CORTE DE RES"} {
		if !strings.Contains(papel, quiere) {
			t.Errorf("el ticket no trae el renglón %q:\n%s", quiere, papel)
		}
	}
	if !strings.Contains(papel, "18.50   EX") {
		t.Errorf("el renglón exento no sale marcado EX:\n%s", papel)
	}
	if !strings.Contains(papel, "BASE EXENTA:") || !strings.Contains(papel, "37,00") {
		t.Errorf("el ticket no trae la base exenta de 37,00:\n%s", papel)
	}
	if !strings.Contains(papel, "TOTAL Bs.:                           57,00") {
		t.Errorf("el total del ticket no es 57,00:\n%s", papel)
	}
}
