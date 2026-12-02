/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package io.kubevela.definitions

import com.sun.net.httpserver.HttpServer
import java.net.InetSocketAddress
import kotlin.system.exitProcess

/** Handler answers one function's calls: its params as JSON in, its returns as JSON out. */
typealias Handler = (String) -> String

/**
 * serve answers calls to handlers on port: a POST to /<function> with its
 * params, replied to with its returns. Handlers are named by function.
 */
fun serve(handlers: Map<String, Handler>, port: Int): HttpServer {
    val server = HttpServer.create(InetSocketAddress(port), 0)
    server.createContext("/") { ex ->
        val fn = if (ex.requestMethod == "POST") handlers[ex.requestURI.path.trimStart('/')] else null
        if (fn == null) {
            ex.sendResponseHeaders(404, -1)
            ex.close()
            return@createContext
        }
        val (status, reply) = try {
            200 to fn(ex.requestBody.readBytes().decodeToString().ifEmpty { "{}" })
        } catch (e: Exception) {
            500 to e.toString()
        }
        val bytes = reply.encodeToByteArray()
        ex.responseHeaders.add("Content-Type", if (status == 200) "application/json" else "text/plain")
        ex.sendResponseHeaders(status, bytes.size.toLong())
        ex.responseBody.use { it.write(bytes) }
    }
    server.start()
    return server
}

/**
 * crateMain prints c's document, or serves handlers on PORT where
 * VELA_PACKAGE names the package the crate installs this program to answer.
 */
fun crateMain(c: Crate, handlers: Map<String, Handler> = emptyMap()) {
    if (System.getenv("VELA_PACKAGE").isNullOrEmpty()) {
        print(c.publish())
        return
    }
    if (handlers.isEmpty()) {
        System.err.println("package ${System.getenv("VELA_PACKAGE")}: no handlers")
        exitProcess(1)
    }
    serve(handlers, (System.getenv("PORT") ?: "8080").toInt())
}
