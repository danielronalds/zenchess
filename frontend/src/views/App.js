import m from "mithril";
import Chessboard from "./Chessboard";
import { WEBSERVER_PORT, WEBSOCKET_AWAITING_MOVE, WEBSOCKET_CONNECTED } from "../utils";
import ChessGame from "../models/ChessGame";

const App = {
  playerColor: "white",
  oninit: () => {
    const websocket = new WebSocket("ws://localhost:" + WEBSERVER_PORT + "/ws")

    websocket.addEventListener("open", () => console.log("Connected to server"));
    websocket.addEventListener("close", () => console.log("Disconnected to server"));
    websocket.addEventListener("error", (e) => console.log("Error occured! " + JSON.parse(e)));

    websocket.addEventListener("message", (event) => {
      console.log("recieived message")
      console.log(event)

      const msg = JSON.parse(event.data);

      if (msg.name == WEBSOCKET_CONNECTED) {
        console.log(msg.data)
        ChessGame.board = msg.data.board;
        App.playerColor = msg.data.isWhite ? "white" : "black";
        m.redraw();
        return;
      }

      if (msg.name != WEBSOCKET_AWAITING_MOVE) return;

      ChessGame.board = msg.data;
      m.redraw();

      while (ChessGame.queuedMove == null) {
        continue;
      }

      websocket.send({
        board: ChessGame.board,
        move: ChessGame.queuedMove
      });

      ChessGame.queuedMove = null;
    })
  },
  view: () => {
    return m("div", {
      class: "h-screen w-screen flex justify-center items-center bg-gradient-to-r from-blue-200 to-cyan-200"
    }, m(Chessboard, { size: 90 * 8, player: App.playerColor }))
  }
};

export default App;
