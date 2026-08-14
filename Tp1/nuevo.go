package main

import (
	"fmt" //Que es esto: https://pkg.go.dev/fmt documentación de go. Este es el equivalente a el printf o una biblioteca de Strings.
	"runtime"

	//Contiene herramientas para hacer printf, sprintf, fprint, etc.
	"net/http" //Que es esto: Biblioteca que trabaja HTTP,provee soporte para post,get, head, y postform.
)

func main() {
	//1-Definimos el contenido de HTML. El equivalente a pasar a una variable un "archivo"
	htmlContent := `<!DOCTYPE html> 
	<html>
	<head><title>Hola Mundo</title></head>
	<body><h1>¡Servidor Funcionando!</h1></body>
	</html>`
	aboutContent := `<!DOCTYPE html>
	<html>
	<head><title>Acerca del servidor</title></head>
	<body>
  	<h1>Sobre este servidor</h1>
  	<p>Servidor HTTP simple escrito en Go, usando net/http.</p>
  	<p>Versión de Go: %s</p>
	</body>
	</html>`
	//Contenido HTML. Contiene la "pagina", al ser "Texto" debe ir con comillas arriba
	//2-Registramos un manejador o handler para la ruta raiz "/"

	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, aboutContent, runtime.Version())
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		//Contenido de explicación de Claude
		/*http.HandleFunc(...): es una función del paquete net/http que asocia una ruta URL con una función que la va a atender.
		//Comentario mio: El equivalente a tener un direccionador, HTTP a una función

				 Se registra en el DefaultServeMux, que es el enrutador (router) global que usa el paquete http si vos no creás uno propio.
				//Comentario mio: Supongo que es un mux en el sentido de que a medida vas necesitando usar un POST o un GET deja pasar la información por un canal.

				 "/": es el patrón de ruta. En este caso, "/" matchea cualquier request cuya ruta no coincida con otro patrón más específico registrado.
				  — o sea, funciona como catch-all para todo lo que no tenga un handler más preciso.
				  //Comentario mio, es basicamente agarrar y especificar para qué tipo de URLS va a funcionar. Elegimos TODAS.


				  func(w http.ResponseWriter, r *http.Request) {...}: es la función handler en sí, definida como función anónima (closure).
				  Recibe dos parámetros:
				  w http.ResponseWriter: es la interfaz que usás para escribir la respuesta que se le va a mandar al cliente (con w.Write(...),
				  fmt.Fprintf(w, ...), etc.).
		  		  r *http.Request: es un puntero a la struct que representa la request entrante, con todo su contenido (headers, método, body, query params, etc.). */

		//Comentario mio, en resumen, agarra la request y la interfaz de respuesta y hace algo, es una función anonima, pero no hay más detalle.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		//Contenido de explicacion de Claude
		/*w.Header(): w es el http.ResponseWriter que vimos antes.
				  Llamar a .Header() devuelve un valor de tipo http.Header (que en el fondo es un map[string][]string),
				  representando los headers que vas a mandar en la respuesta.

				  //Comentario mio, basicamente nos esta dando un header sin nada.

				  .Set("Content-Type", "text/html; charset=utf-8"): Set es un método de http.Header que asigna el valor de un header,
		 		  reemplazando cualquier valor previo que tuviera esa clave (a diferencia de .Add(), que agregaría un valor adicional sin pisar el existente).
				  Acá estás fijando el header Content-Type con el valor text/html; charset=utf-8.*/

		//Comentario mio: Basicamente hay dos partes en una pagina http: header (no confundir con el head de la pagina http) y body. Acá estamos modificando el head de una pagina, luego utilizaremos Fprint para modificar el body
		fmt.Fprint(w, htmlContent)
		//Comentario mio, La funcion Fprint utiliza un E/S para imprimir en el body, w es como una especie de canal que es capaz de devolver una consulta.
	})

	port := ":8080"
	fmt.Printf("Servidor escuchando en http://localhost%s\n", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		fmt.Printf("Error al iniciar el servidor: %s\n", err)
	}
}
