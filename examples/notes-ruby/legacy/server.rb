# Legacy Ruby (WEBrick) notes API used to test go-anything against a Ruby stack.
require "webrick"
require "json"
require "securerandom"
require "time"

notes = [
  { "id" => 1, "uuid" => SecureRandom.uuid, "text" => "port to go", "score" => 1.0, "tags" => ["work"], "created_at" => Time.now.utc.iso8601(3) },
  { "id" => 2, "uuid" => SecureRandom.uuid, "text" => "write tests", "score" => 2.5, "tags" => [], "created_at" => Time.now.utc.iso8601(3) }
]
next_id = 3
server = WEBrick::HTTPServer.new(Port: Integer(ENV.fetch("PORT", "8300")), BindAddress: "127.0.0.1", AccessLog: [], Logger: WEBrick::Log.new(File::NULL))

json = ->(res, status, body) { res.status = status; res["Content-Type"] = "application/json"; res.body = JSON.generate(body) }

server.mount_proc "/health" do |_req, res|
  res["Content-Type"] = "text/plain"; res.body = "ok"
end
server.mount_proc "/old-notes" do |_req, res|
  res.set_redirect(WEBrick::HTTPStatus::MovedPermanently, "/api/notes")
end
server.mount_proc "/api/notes" do |req, res|
  id = req.path[%r{\A/api/notes/(\d+)\z}, 1]&.to_i
  case [req.request_method, id.nil?]
  when ["GET", true]
    list = notes
    list = list.select { |n| n["tags"].include?(req.query["tag"]) } if req.query["tag"]
    json.(res, 200, { "notes" => list, "total" => list.size })
  when ["POST", true]
    body = JSON.parse(req.body || "{}") rescue {}
    next json.(res, 400, { "error" => "text is required" }) if body["text"].to_s.empty?
    n = { "id" => next_id, "uuid" => SecureRandom.uuid, "text" => body["text"], "score" => 0.0, "tags" => body["tags"] || [], "created_at" => Time.now.utc.iso8601(3) }
    next_id += 1; notes << n
    res["Location"] = "http://#{req.host}:#{req.port}/api/notes/#{n["id"]}"
    json.(res, 201, n)
  when ["GET", false]
    n = notes.find { |x| x["id"] == id }
    n ? json.(res, 200, n) : json.(res, 404, { "error" => "note #{id} not found" })
  when ["DELETE", false]
    before = notes.size; notes.reject! { |x| x["id"] == id }
    if notes.size < before then res.status = 204 else json.(res, 404, { "error" => "note #{id} not found" }) end
  else
    json.(res, 405, { "error" => "method not allowed" })
  end
end
trap("INT") { server.shutdown }; trap("TERM") { server.shutdown }
server.start
