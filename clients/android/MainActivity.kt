package com.darknexus.client

import android.os.Bundle
import android.widget.Button
import android.widget.EditText
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import okhttp3.*
import org.json.JSONObject
import java.io.IOException

class MainActivity : AppCompatActivity() {
    private lateinit var client: OkHttpClient
    private var token: String? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        client = OkHttpClient()

        val loginBtn = findViewById<Button>(R.id.loginBtn)
        val walletInput = findViewById<EditText>(R.id.walletInput)

        loginBtn.setOnClickListener {
            val wallet = walletInput.text.toString()
            login(wallet)
        }

        val getConfigBtn = findViewById<Button>(R.id.getConfigBtn)
        getConfigBtn.setOnClickListener {
            getVPNConfig()
        }
    }

    private fun login(wallet: String) {
        val body = FormBody.Builder()
            .add("wallet", wallet)
            .build()
        val request = Request.Builder()
            .url("http://panel.onion/api/login")
            .post(body)
            .build()

        client.newCall(request).enqueue(object : Callback {
            override fun onFailure(call: Call, e: IOException) {
                runOnUiThread { Toast.makeText(this@MainActivity, "Network error", Toast.LENGTH_SHORT).show() }
            }
            override fun onResponse(call: Call, response: Response) {
                val json = JSONObject(response.body?.string() ?: "{}")
                token = json.optString("token")
                runOnUiThread { Toast.makeText(this@MainActivity, "Login success", Toast.LENGTH_SHORT).show() }
            }
        })
    }

    private fun getVPNConfig() {
        if (token == null) {
            Toast.makeText(this, "Login first", Toast.LENGTH_SHORT).show()
            return
        }
        val request = Request.Builder()
            .url("http://panel.onion/api/vpn/user")
            .addHeader("Authorization", "Bearer $token")
            .post(RequestBody.create(null, ""))
            .build()

        client.newCall(request).enqueue(object : Callback {
            override fun onFailure(call: Call, e: IOException) {
                runOnUiThread { Toast.makeText(this@MainActivity, "Failed", Toast.LENGTH_SHORT).show() }
            }
            override fun onResponse(call: Call, response: Response) {
                val config = response.body?.string() ?: ""
                // Save config and trigger WireGuard (requires root or VPNService)
                runOnUiThread { Toast.makeText(this@MainActivity, "Config received", Toast.LENGTH_LONG).show() }
            }
        })
    }
}
