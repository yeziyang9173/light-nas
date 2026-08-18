package com.lightnas.mobile;

import android.app.Activity;
import android.content.Intent;
import android.content.SharedPreferences;
import android.net.Uri;
import android.os.Bundle;
import android.provider.OpenableColumns;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;

import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

public class MainActivity extends Activity {
    private static final int PICK_FILE = 42;
    private EditText lanUrl, easyTierUrl, username, password;
    private TextView status;
    private String session;
    private String selectedBaseUrl;

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        buildUi();
    }

    private void buildUi() {
        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setPadding(32, 40, 32, 24);
        SharedPreferences prefs = getSharedPreferences("lightnas", MODE_PRIVATE);
        lanUrl = field("局域网地址（优先）", prefs.getString("lan_url", "http://192.168.1.100:8080"));
        easyTierUrl = field("EasyTier 虚拟地址（备用）", prefs.getString("easytier_url", "http://10.144.144.1:8080"));
        username = field("用户名", "demo");
        password = field("密码", ""); password.setInputType(0x81);
        root.addView(lanUrl); root.addView(easyTierUrl); root.addView(username); root.addView(password);

        Button login = button("登录并查询节点");
        login.setOnClickListener(new View.OnClickListener() { public void onClick(View v) { login(); } }); root.addView(login);
        Button node = button("刷新存储节点");
        node.setOnClickListener(new View.OnClickListener() { public void onClick(View v) { fetchNode(); } }); root.addView(node);
        Button upload = button("选择文件并上传");
        upload.setOnClickListener(new View.OnClickListener() { public void onClick(View v) { startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).setType("*/*").addCategory(Intent.CATEGORY_OPENABLE), PICK_FILE); } });
        root.addView(upload);
        status = new TextView(this); status.setPadding(0, 24, 0, 0); root.addView(status);
        setContentView(root);
    }

    private EditText field(String hint, String value) {
        EditText e = new EditText(this); e.setHint(hint); e.setText(value); e.setSingleLine(true);
        e.setPadding(0, 18, 0, 18); return e;
    }
    private Button button(String text) { Button b = new Button(this); b.setText(text); return b; }
    private String api(String path) { return selectedBaseUrl.replaceAll("/$", "") + path; }
    private void message(final String text) { runOnUiThread(new Runnable() { public void run() { status.setText(text); } }); }

    private void login() {
        final String body = "{\"username\":\"" + json(username.getText().toString()) + "\",\"password\":\"" + json(password.getText().toString()) + "\"}";
        new Thread(new Runnable() { public void run() {
            try {
                chooseEndpoint();
                HttpURLConnection c = request(api("/api/login"), "POST", "application/json");
                write(c, body); int code = c.getResponseCode();
                if (code != 200) throw new Exception(read(c));
                session = c.getHeaderField("Set-Cookie"); message("登录成功\n" + read(c)); fetchNode();
            } catch (Exception e) { message("登录失败：" + e.getMessage()); }
        }}).start();
    }

    private void fetchNode() {
        new Thread(new Runnable() { public void run() { try {
            chooseEndpoint();
            HttpURLConnection c = request(api("/api/storage-node"), "GET", null); auth(c);
            int code = c.getResponseCode(); if (code != 200) throw new Exception(read(c));
            JSONObject o = new JSONObject(read(c));
            message("节点在线\n" + o.toString(2));
        } catch (Exception e) { message("节点查询失败：" + e.getMessage()); } }}).start();
    }

    @Override protected void onActivityResult(int req, int result, Intent data) {
        super.onActivityResult(req, result, data);
        if (req == PICK_FILE && result == RESULT_OK && data != null) upload(data.getData());
    }

    private void upload(final Uri uri) {
        new Thread(new Runnable() { public void run() { try {
            chooseEndpoint();
            String boundary = "----LightNas" + System.currentTimeMillis();
            HttpURLConnection c = request(api("/api/upload?path=/"), "POST", "multipart/form-data; boundary=" + boundary); auth(c);
            OutputStream out = c.getOutputStream(); String name = fileName(uri);
            out.write(("--" + boundary + "\r\nContent-Disposition: form-data; name=\"file\"; filename=\"" + name + "\"\r\nContent-Type: application/octet-stream\r\n\r\n").getBytes(StandardCharsets.UTF_8));
            InputStream in = getContentResolver().openInputStream(uri); byte[] buf = new byte[8192]; int n; while ((n = in.read(buf)) >= 0) out.write(buf, 0, n); in.close();
            out.write(("\r\n--" + boundary + "--\r\n").getBytes(StandardCharsets.UTF_8)); out.close();
            int code = c.getResponseCode(); if (code != 200 && code != 201) throw new Exception(read(c)); message("上传完成：" + read(c));
        } catch (Exception e) { message("上传失败：" + e.getMessage()); } }}).start();
    }

    private HttpURLConnection request(String url, String method, String contentType) throws Exception { HttpURLConnection c = (HttpURLConnection)new URL(url).openConnection(); c.setRequestMethod(method); c.setConnectTimeout(10000); c.setReadTimeout(30000); if (contentType != null) { c.setDoOutput(true); c.setRequestProperty("Content-Type", contentType); } return c; }
    private void chooseEndpoint() throws Exception {
        String lan = lanUrl.getText().toString().trim().replaceAll("/$", "");
        String easyTier = easyTierUrl.getText().toString().trim().replaceAll("/$", "");
        getSharedPreferences("lightnas", MODE_PRIVATE).edit().putString("lan_url", lan).putString("easytier_url", easyTier).apply();
        if (probe(lan)) {
            selectedBaseUrl = lan;
            message("当前链路：局域网\n" + selectedBaseUrl);
            return;
        }
        if (probe(easyTier)) {
            selectedBaseUrl = easyTier;
            message("当前链路：EasyTier\n" + selectedBaseUrl);
            return;
        }
        throw new Exception("局域网和 EasyTier 地址均不可达");
    }
    private boolean probe(String base) {
        if (base == null || base.length() == 0) return false;
        HttpURLConnection c = null;
        try {
            c = (HttpURLConnection)new URL(base + "/api/bootstrap").openConnection();
            c.setRequestMethod("GET"); c.setConnectTimeout(1500); c.setReadTimeout(1500);
            return c.getResponseCode() == 200;
        } catch (Exception ignored) { return false; }
        finally { if (c != null) c.disconnect(); }
    }
    private void auth(HttpURLConnection c) { if (session != null) c.setRequestProperty("Cookie", session.split(";", 2)[0]); }
    private void write(HttpURLConnection c, String body) throws Exception { c.getOutputStream().write(body.getBytes(StandardCharsets.UTF_8)); c.getOutputStream().close(); }
    private String read(HttpURLConnection c) throws Exception { InputStream in = c.getErrorStream() != null ? c.getErrorStream() : c.getInputStream(); ByteArrayOutputStream out = new ByteArrayOutputStream(); byte[] b = new byte[4096]; int n; while ((n = in.read(b)) > 0) out.write(b, 0, n); return out.toString("UTF-8"); }
    private String json(String s) { return s.replace("\\", "\\\\").replace("\"", "\\\""); }
    private String fileName(Uri uri) { String n = uri.getLastPathSegment(); return n == null ? "upload.bin" : n.replaceAll("^.*/", ""); }
}
