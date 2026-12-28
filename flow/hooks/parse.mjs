// 把一段 shell 文字拆成一個個指令,支援 bash 與 PowerShell。
//
// 引號、註解、重新導向與 heredoc 都要認得,否則 commit 訊息裡提到 git push 也會被誤判。
// 每個指令是 { words, stdin, piped }:參數、餵給它的 heredoc 內容、輸出是否接到下一個指令。

export const OPEN = { scope: "open" }; // 子 shell 開始:裡面切換資料夾不影響外面
export const CLOSE = { scope: "close" };

// <<EOF、<<-EOF、<<'EOF'、<<"有空白的結尾"、<<\EOF
const HEREDOC = /^<<(-?)[ \t]*(?:(['"])(.*?)\2|(\\?)([^\s'"<>;&|()]+))/;

export function parse(text, shell = "bash") {
  const commands = [];
  scan(text, 0, shell === "powershell", "", commands);
  return commands;
}

// scan 從 start 讀到 end 字元(或文字結尾),把找到的指令放進 commands,回傳讀到的位置。
function scan(text, start, ps, end, commands) {
  let i = start;
  let word = null; // null 代表目前不在任何字裡面,和空字串 "" 不同
  let next = ""; // 下一個字的用途:"drop" 是重新導向的目標,"stdin" 是 here-string
  let command = { words: [], stdin: "", piped: false };
  let heredocs = [];

  const add = (s) => {
    word = (word ?? "") + s;
  };
  const endWord = () => {
    if (word === null) return;
    if (next === "stdin") command.stdin += `${word}\n`;
    else if (next !== "drop") command.words.push(word);
    word = null;
    next = "";
  };
  const endCommand = () => {
    endWord();
    next = "";
    if (command.words.length) commands.push(command);
    command = { words: [], stdin: "", piped: false };
  };
  const nested = (from, close) => {
    commands.push(OPEN);
    const stop = scan(text, from, ps, close, commands);
    commands.push(CLOSE);
    return stop;
  };
  // 巢狀指令的原文留在字裡,之後才看得出「這個值要執行後才知道」。
  const substitute = (from, close) => {
    const stop = nested(from, close);
    add(text.slice(i, stop));
    i = stop;
  };

  while (i < text.length) {
    const c = text[i];
    const peek = text[i + 1];

    if (end && c === end) {
      endCommand();
      return i + 1;
    }
    if (c === "\n") {
      endCommand();
      i++;
      for (const heredoc of heredocs) i = readHeredoc(text, i, heredoc, commands);
      heredocs = [];
    } else if (c === " " || c === "\t" || c === "\r") {
      endWord();
      i++;
    } else if (ps && c === "<" && peek === "#") {
      const close = text.indexOf("#>", i); // PowerShell 的區塊註解
      i = close === -1 ? text.length : close + 2;
    } else if (c === "#" && word === null) {
      while (i < text.length && text[i] !== "\n") i++;
    } else if (ps && c === "@" && (peek === "'" || peek === '"') && word === null) {
      i = readHereString(text, i, peek, add, commands);
    } else if (c === "'" || (!ps && c === "$" && peek === "'")) {
      const escapes = c === "$"; // $'...' 裡的反斜線有作用,一般單引號沒有
      i += escapes ? 2 : 1;
      add("");
      while (i < text.length) {
        if (text[i] === "'" && ps && text[i + 1] === "'") i++;
        else if (text[i] === "'") break;
        else if (escapes && text[i] === "\\") i++;
        add(text[i++] ?? "");
      }
      i++;
    } else if (c === '"') {
      i++;
      add("");
      while (i < text.length && !(text[i] === '"' && !(ps && text[i + 1] === '"'))) {
        const d = text[i];
        const e = text[i + 1];
        if (d === "$" && e === "(") substitute(i + 2, ")");
        else if (!ps && d === "`") substitute(i + 1, "`");
        else if (ps ? d === "`" || d === '"' : d === "\\" && /["\\$`\n]/.test(e ?? "")) {
          add(e ?? "");
          i += 2;
        } else {
          add(d);
          i++;
        }
      }
      i++;
    } else if (c === "$" && peek === "(") {
      substitute(i + 2, ")");
    } else if (c === "$" && peek === "{") {
      const close = text.indexOf("}", i);
      const stop = close === -1 ? text.length : close + 1;
      add(text.slice(i, stop));
      i = stop;
    } else if (c === "`" && !ps) {
      substitute(i + 1, "`");
    } else if (c === (ps ? "`" : "\\")) {
      // 跳脫字元;放在行尾代表下一行還是同一個指令
      const newline = /^\r?\n/.exec(text.slice(i + 1, i + 3));
      if (newline) i += 1 + newline[0].length;
      else {
        add(peek ?? "");
        i += 2;
      }
    } else if (c === ">" || c === "<" || (c === "&" && peek === ">")) {
      if (word !== null && /^(\d+|\*)$/.test(word)) word = null; // 2> 的 2 不是參數
      else endWord();
      const heredoc = c === "<" && !ps && HEREDOC.exec(text.slice(i, i + 200));
      if (heredoc && text[i + 2] !== "<") {
        const [all, dash, quote, quoted, escaped, plain] = heredoc;
        heredocs.push({ command, delimiter: quoted ?? plain, stripTabs: dash === "-", literal: Boolean(quote || escaped) });
        i += all.length;
      } else if (!ps && text.startsWith("<<<", i)) {
        next = "stdin";
        i += 3;
      } else {
        i++;
        while (/[<>|&]/.test(text[i] ?? "")) i++;
        if (text[i] === "(") i = nested(i + 1, ")");
        else next = "drop";
      }
    } else if (c === "&" || c === "|" || c === ";" || c === ")") {
      endWord();
      if (c === "|" && peek !== "|") command.piped = true;
      endCommand();
      i += peek === c ? 2 : 1;
    } else if (c === "(") {
      if (word !== null || command.words.length) substitute(i + 1, ")");
      else i = nested(i + 1, ")");
    } else if ((c === "{" || c === "}") && (ps || (word === null && /^(\s|;|$)/.test(peek ?? "")))) {
      endCommand();
      i++;
    } else {
      add(c);
      i++;
    }
  }
  endCommand();
  return i;
}

function readHeredoc(text, start, { command, delimiter, stripTabs, literal }, commands) {
  let i = start;
  let body = "";
  while (i < text.length) {
    let stop = text.indexOf("\n", i);
    if (stop === -1) stop = text.length;
    const line = text.slice(i, stop).replace(/\r$/, "");
    i = Math.min(stop + 1, text.length);
    if ((stripTabs ? line.replace(/^\t+/, "") : line) === delimiter) break;
    body += `${line}\n`;
  }
  command.stdin += body;
  if (!literal) scanSubstitutions(body, false, commands);
  return i;
}

function readHereString(text, start, quote, add, commands) {
  const open = text.indexOf("\n", start);
  const close = text.indexOf(`\n${quote}@`, start);
  if (open === -1 || close === -1) {
    add(text.slice(start, start + 2));
    return start + 2;
  }
  const body = text.slice(open + 1, Math.max(open + 1, close));
  add(body);
  if (quote === '"') scanSubstitutions(body, true, commands);
  return close + 3;
}

// 沒加引號的 heredoc 仍會執行裡面的 $( ) 與反引號。
function scanSubstitutions(body, ps, commands) {
  let i = 0;
  while (i < body.length) {
    const dollar = body[i] === "$" && body[i + 1] === "(";
    if (dollar || (!ps && body[i] === "`")) {
      commands.push(OPEN);
      i = scan(body, i + (dollar ? 2 : 1), ps, dollar ? ")" : "`", commands);
      commands.push(CLOSE);
    } else {
      i += body[i] === (ps ? "`" : "\\") ? 2 : 1;
    }
  }
}
