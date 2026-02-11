## Prueba Técnica: Cinema Reviews

### Propósito

Construir un pequeño prototipo full-stack utilizando un backend en Go provisto y un frontend desarrollado desde cero con Angular + PrimeNG. Se evaluará tu capacidad para implementar funcionalidades de extremo a extremo, la claridad de tu código, tus decisiones de UI/UX y tu comprensión de la solución que entregas.

Puedes utilizar herramientas de IA si lo deseas, pero debes entender lo que implementas. Se realizarán preguntas sobre el código entregado y las decisiones tomadas.

### Notas Importantes

* Este no es un ejercicio de autenticación de nivel productivo.
* No se requiere seguridad ni persistencia de sesión.
* El login es “en memoria” para el frontend: si recargas la página o cambias de pestaña, es válido que se pierda el estado de la sesión.

---

## Qué se proporciona (Base del Backend)

Se entrega un proyecto en Go que puede iniciarse con un solo comando. El backend incluye endpoints para:

* Obtener una lista paginada de películas (cada película incluye una URL de imagen de portada y el rating promedio actual).
* Obtener el detalle de una película.
* Obtener los horarios (showtimes) de una película.
* Registrar un usuario.
* Iniciar sesión (valida correo y contraseña y retorna la información del usuario).

Algunos endpoints están intencionalmente incompletos y deben ser implementados por ti (ver más abajo).

---

## Funcionalidades Requeridas

### 1) Layout de una sola página

El frontend debe ser una sola pantalla con overlays (diálogos / sidebars / paneles). No es necesario implementar routing.

#### Navbar Superior

* Dos botones:

  * **Login** (abre un modal)
  * **Register** (abre un modal)

#### Después de iniciar sesión

* Ocultar los botones de Login/Register.
* Mostrar un ícono de usuario en el navbar (puede ser:

  * la inicial del nombre del usuario, o
  * la URL del avatar del usuario si existe).
* Al hacer clic en el ícono del usuario, mostrar un pequeño menú con:

  1. **View Favorites**
  2. **Logout** (limpia el estado del usuario en memoria)

> Nota: No es necesario mantener la sesión activa al recargar la página o cambiar de pestaña.

---

### 2) Listado de películas (cards + paginación)

Debajo del navbar, mostrar un listado paginado de tarjetas de películas. Cada tarjeta debe mostrar:

* Imagen de portada de la película (URL provista por el backend)
* Nombre / título de la película
* Rating promedio (ya provisto por el backend)
* Botón de **Favorite** (deshabilitado si el usuario no ha iniciado sesión)
* La descripción de la película NO debe mostrarse completa en la tarjeta; debe mostrarse al hacer hover mediante un tooltip.

---

### 3) Sección de detalle de película (en la misma página)

Al hacer clic en una tarjeta de película, mostrar una sección de detalle debajo del listado (en la misma página), que incluya:

* Imagen de portada
* Título
* Descripción completa
* Rating promedio
* Botón de favoritos
* Un botón para ver horarios / showtimes:

  * Usar un panel o accordion para mostrar los horarios obtenidos del backend.
  * Cada showtime debe incluir:

    * fecha/hora (en formato de hora de Ecuador enviado por el backend)
    * tag de estado (available / over / cancelled)
    * tag VIP (VIP / non-VIP)

---

### 4) Comentarios

En la sección de detalle de la película:

* Mostrar una sección “Comments” con una lista simple de comentarios (lista plana, sin respuestas).
* Agregar opciones de ordenamiento para los comentarios:

  * Ordenar por **published_at**
  * Ascendente / Descendente
* Agregar un campo de texto al final de la sección de comentarios:

  * Limitado visualmente a un máximo de 2 líneas
  * Botón “Send” para enviar el comentario
  * El envío de comentarios debe estar deshabilitado si no hay un usuario logueado.

---

### 5) Calificación (1–5 estrellas)

En la sección de detalle de la película:

* Permitir que los usuarios logueados califiquen la película usando un control de estrellas (1–5).
* El control de calificación debe estar deshabilitado si no hay un usuario logueado.
* Las calificaciones son valores enteros del 1 al 5.

---

## Implementación Requerida en el Backend (Lo que debes implementar)

El backend base incluye placeholders para algunos endpoints. Debes implementar:

1. **Obtener los comentarios de una película** (incluyendo ordenamiento por published_at y asc/desc).
2. **Agregar un comentario a una película** (solo si el frontend provee un userId).
3. **Calificar una película** (valor entero de 1 a 5).

---

## Opcional (Bonus)

Estos puntos son opcionales y solo deben implementarse si dispones de tiempo suficiente:

### Bonus A) Funcionalidad de Favoritos

* Implementar la funcionalidad de favoritos:

  * Agregar / quitar una película de favoritos para el usuario actual.
  * La opción “View Favorites” debe abrir un sidebar/drawer.
  * El listado de favoritos en el sidebar debe mostrar (no es necesaria la imagen de portada):

    * nombre de la película
    * descripción truncada a un máximo de 3 líneas + tooltip para ver la descripción completa
    * rating promedio

### Bonus B) Respuestas a comentarios

* Agregar la capacidad de responder a comentarios (comentarios anidados).
  Esto no es obligatorio y solo debe intentarse si todo lo demás está completo.

---

## Entregable

* Código fuente del frontend y backend.
* Un README corto que explique:

  * Cómo ejecutar el backend y el frontend
  * Qué funcionalidades obligatorias fueron completadas
  * Qué funcionalidades opcionales (si existen) fueron completadas
  * Cualquier trade-off o limitación conocida

---

## Sugerencias de UI (opcional)

Puedes utilizar componentes de PrimeNG como:

* Dialog, Sidebar/Drawer, Tooltip, Rating, Panel/Accordion, Card, Paginator, Menu, Toast
