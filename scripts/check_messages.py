"""用 Anthropic SDK 验收本地网关。上游由本脚本模拟，无需真实模型密钥。"""
import json
import os
import socket
import subprocess
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, HTTPServer

from anthropic import Anthropic


class Mock(BaseHTTPRequestHandler):
    def do_POST(self):
        req = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        assert self.path == "/v1/chat/completions"
        assert req["tools"][0]["function"]["name"] == "weather"
        self.send_response(200)
        stream = req["stream"]
        self.send_header("Content-Type", "text/event-stream" if stream else "application/json")
        self.end_headers()
        base = dict(id="mock", model="demo")
        usage = dict(prompt_tokens=9, completion_tokens=4)
        call = dict(index=0, id="abc", type="function",
                    function=dict(name="weather", arguments='{"city":"Shanghai"}'))
        if not stream:
            choice = dict(message=dict(tool_calls=[call]), finish_reason="tool_calls")
            self.wfile.write(json.dumps(dict(**base, choices=[choice], usage=usage)).encode())
            return

        def send(choices, **extra):
            data = json.dumps(dict(**base, choices=choices, **extra))
            self.wfile.write(f"data: {data}\n\n".encode())

        # 故意把工具参数切在 JSON 中间，检查客户端能否还原完整对象。
        call["function"]["arguments"] = '{"city":'
        send([dict(delta=dict(content="hello"))])
        send([dict(delta=dict(tool_calls=[call]))])
        tail = dict(index=0, function=dict(arguments='"Shanghai"}'))
        send([dict(delta=dict(tool_calls=[tail]), finish_reason="tool_calls")])
        send([], usage=usage)
        self.wfile.write(b"data: [DONE]\n\n")


with HTTPServer(("127.0.0.1", 0), Mock) as mock:
    threading.Thread(target=mock.serve_forever, daemon=True).start()
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        addr = f"127.0.0.1:{sock.getsockname()[1]}"
    env = dict(os.environ, SEIKOGW_POLICY="", SEIKOGW_LISTEN=addr,
               SEIKOGW_KEY="local", SEIKOGW_UPSTREAM_KEY="mock",
               SEIKOGW_UPSTREAM_URL=f"http://127.0.0.1:{mock.server_port}")
    proc = subprocess.Popen([sys.argv[1]], env=env)
    try:
        for _ in range(100):
            try:
                with socket.create_connection(tuple(addr.split(":")), timeout=0.1):
                    break
            except OSError:
                time.sleep(0.02)
        with Anthropic(api_key="local", base_url="http://" + addr, max_retries=0, timeout=5) as client:
            params = dict(model="demo", max_tokens=50,
                          tools=[dict(name="weather", input_schema={"type": "object"})],
                          messages=[dict(role="user", content="weather?")])
            reply = client.messages.create(**params)
            with client.messages.stream(**params) as events:
                assert "".join(events.text_stream) == "hello"
                final = events.get_final_message()
            for msg in (reply, final):
                assert msg.stop_reason == "tool_use"
                assert msg.content[-1].input == {"city": "Shanghai"}
                assert msg.usage.output_tokens == 4
            print("Anthropic SDK OK", final.usage)
    finally:
        proc.terminate()
        proc.wait()
        mock.shutdown()
