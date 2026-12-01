#include "Database.h"
#include <algorithm>
#include <charconv>
#include <filesystem>
#include <fstream>
#include <sstream>
#include <stdexcept>
#include <unistd.h>

using namespace std;

namespace {
    
int number(const string& s) {
    int value;
    auto result = from_chars(s.data(), s.data() + s.size(), value);
    if (result.ec != errc{} || result.ptr != s.data() + s.size())
        throw invalid_argument("Expected a 32-bit integer: " + s);
    return value;
}

bool validName(const string& s) {
    if (s.empty()) return false;
    for (unsigned char c : s)
        if (!((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
              (c >= '0' && c <= '9') || c == '_' || c == '-')) return false;
    return true;
}

void inorder(const Node* p, vector<int>& out) {
    if (!p) return;
    inorder(p->left, out); out.push_back(p->key); inorder(p->right, out);
}

string format(const vector<string>& values) {
    ostringstream out;
    out << '[';
    for (size_t i = 0; i < values.size(); ++i) {
        if (i) out << ' ';
        out << values[i];
    }
    out << ']';
    return out.str();
}

string formatTree(const vector<int>& values) {
    ostringstream out;
    out << '[';
    for (size_t i = 0; i < values.size(); ++i) {
        if (i) out << ' ';
        out << values[i];
    }
    out << ']';
    return out.str();
}

void drawTree(const Node* node, const string& indent, const string& label, ostringstream& out) {
    if (!node) return;
    int leftHeight = node->left ? node->left->height : 0;
    int rightHeight = node->right ? node->right->height : 0;
    out << indent << label << node->key << " (h=" << node->height
        << ", b=" << rightHeight - leftHeight << ")\n";
    drawTree(node->left, indent + "    ", "L: ", out);
    drawTree(node->right, indent + "    ", "R: ", out);
}

string treeDiagram(const Node* root) {
    if (!root) return "[]";
    ostringstream out;
    drawTree(root, "", "ROOT: ", out);
    string result = out.str();
    result.pop_back();
    return result;
}

const map<string, int>& commands() {
    static const map<string, int> result = [] {
        map<string, int> m = {
            {"PRINT", 2}, {"MPUSH", 3}, {"MINSERT", 4}, {"MGET", 3},
            {"MDEL", 3}, {"MSET", 4}, {"MLEN", 2},
            {"SPUSH", 3}, {"SPOP", 2}, {"SGET", 2},
            {"QPUSH", 3}, {"QPOP", 2}, {"QGET", 2},
            {"TINSERT", 3}, {"TDEL", 3}, {"TGET", 3}, {"TFIND", 3}, {"ISMEMBER", 3}, {"TSHOW", 2}};
        for (char c : string("MFLSQT")) {
            m[string(1, c) + "CREATE"] = 2;
        }
        for (char c : string("FL")) {
            string p(1, c);
            for (const auto& op : {"PUSH", "PUSHFRONT", "PUSHBACK", "DEL", "DELVAL", "GET", "FIND"}) m[p + op] = 3;
            for (const auto& op : {"PUSHBEFORE", "PUSHAFTER"}) m[p + op] = 4;
            for (const auto& op : {"DELBEFORE", "DELAFTER"}) m[p + op] = 3;
            for (const auto& op : {"DELFRONT", "DELBACK", "LEN", "REVERSE"}) m[p + op] = 2;
        }
        m["LPUSHMANY"] = -1;
        m["LPUSHFRONTMANY"] = -1;
        return m;
    }();
    return result;
}
}

Container::Container(char kind) : type(kind) {
    if (string("MFLSQT").find(type) == string::npos) throw invalid_argument("Unknown type");
    if (type == 'M') initArray(array);
}

Container::~Container() {
    freeArray(array); freeList(singly); freeDoublyList(doubly);
    freeStack(stack); freeQueue(queue); freeMemory(tree);
}

vector<string> Container::values(bool reverseOrder) const {
    vector<string> out;
    switch (type) {
    case 'M': for (int i = 0; i < array.size; ++i) out.push_back(array.data[i]); break;
    case 'F': for (auto p = singly; p; p = p->next) out.push_back(p->data); break;
    case 'L':
        if (reverseOrder) {
            for (auto p = doubly.tail; p; p = p->prev) out.push_back(p->data);
            return out;
        }
        for (auto p = doubly.head; p; p = p->next) out.push_back(p->data);
        break;
    case 'S': for (auto p = stack; p; p = p->next) out.push_back(p->data); break;
    case 'Q': for (auto p = queue.head; p; p = p->next) out.push_back(p->data); break;
    default: break; 
    }
    if (reverseOrder) reverse(out.begin(), out.end());
    return out;
}

vector<int> Container::treeValues() const {
    vector<int> out;
    if (type == 'T') inorder(tree, out);
    return out;
}

void Database::load(const string& path) {
    map<string, unique_ptr<Container>> loaded;
    if (!filesystem::exists(path)) { containers.clear(); return; }
    ifstream file(path);
    if (!file) throw runtime_error("Cannot read data file");
    string line;
    if (!getline(file, line) || line != "LABSTRUCT 1") throw runtime_error("Invalid file header");
    while (getline(file, line)) {
        istringstream row(line);
        string type, name, countText, token;
        if (!(row >> type >> name >> countText) || type.size() != 1 || !validName(name) || loaded.count(name))
            throw runtime_error("Invalid container record");
        int count = number(countText);
        if (count < 0) throw runtime_error("Negative element count");
        auto item = make_unique<Container>(type[0]);
        vector<string> stackValues;
        SinglyNode** tail = &item->singly;
        for (int i = 0; i < count; ++i) {
            if (!(row >> token)) throw runtime_error("Missing element");
            switch (item->type) {
            case 'M': pushBack(item->array, token); break;
            case 'F': *tail = new SinglyNode{token, nullptr}; tail = &(*tail)->next; break;
            case 'L': pushBackDoubly(item->doubly, token); break;
            case 'S': stackValues.push_back(token); break;
            case 'Q': pushQueue(item->queue, token); break;
            case 'T': {
                int value = number(token);
                if (searchAVL(item->tree, value)) throw runtime_error("Duplicate AVL key");
                item->tree = insert(item->tree, value);
                break;
            }
            }
        }
        if (row >> token) throw runtime_error("Extra data in record");
        for (auto i = stackValues.rbegin(); i != stackValues.rend(); ++i) push(item->stack, *i);
        loaded.emplace(name, move(item));
    }
    if (file.bad()) throw runtime_error("Data file read failed");
    containers.swap(loaded);
}

void Database::save(const string& path) const {
    string pattern = path + ".tmp.XXXXXX";
    vector<char> temp(pattern.begin(), pattern.end()); temp.push_back('\0');
    int fd = mkstemp(temp.data());
    if (fd < 0) throw runtime_error("Cannot create temporary data file");
    close(fd);
    string temporary(temp.data());
    try {
        ofstream file(temporary);
        file.exceptions(ios::failbit | ios::badbit);
        file << "LABSTRUCT 1\n";
        for (const auto& entry : containers) {
            if (entry.second->type == 'T') {
                auto values = entry.second->treeValues();
                file << entry.second->type << ' ' << entry.first << ' ' << values.size();
                for (int value : values) file << ' ' << value;
            } else {
                auto values = entry.second->values();
                file << entry.second->type << ' ' << entry.first << ' ' << values.size();
                for (const string& value : values) file << ' ' << value;
            }
            file << '\n';
        }
        file.close();
        filesystem::rename(temporary, path);
    } catch (...) {
        error_code ignored;
        filesystem::remove(temporary, ignored);
        throw;
    }
}

QueryResult Database::execute(const string& query) {
    istringstream in(query);
    vector<string> args;
    for (string s; in >> s;) args.push_back(s);
    if (args.empty()) throw invalid_argument("Empty query");
    const string& op = args[0];
    auto spec = commands().find(op);
    if (spec == commands().end()) throw invalid_argument("Unknown command: " + op);
    if ((spec->second < 0 && args.size() < 3) ||
        (spec->second >= 0 && args.size() != static_cast<size_t>(spec->second))) {
        throw invalid_argument("Wrong argument count");
    }
    if (!validName(args[1])) throw invalid_argument("Invalid container name");
    int a = 0;
    if (args.size() > 2) {
        try { a = number(args[2]); } catch(...) { /* Если это не число, оставляем 0 */ }
    }
    string valA = args.size() > 2 ? args[2] : "";
    string valB = args.size() > 3 ? args[3] : "";

    auto found = containers.find(args[1]);
    if (op == "PRINT") {
        if (found == containers.end()) throw invalid_argument("Container not found");
        if (found->second->type == 'T') return {formatTree(found->second->treeValues()), false};
        return {format(found->second->values()), false};
    }
    char type = op == "ISMEMBER" ? 'T' : op[0];
    string action = op.substr(1);
    bool create = action == "CREATE";
    bool autoCreate = action == "PUSH" || action == "PUSHFRONT" || action == "PUSHBACK" ||
                      op == "LPUSHMANY" || op == "LPUSHFRONTMANY" || op == "TINSERT";
    if (found != containers.end() && found->second->type != type) throw invalid_argument("Container type mismatch");
    if (create && found != containers.end()) throw invalid_argument("Container already exists");
    if (found == containers.end()) {
        if (!create && !autoCreate) throw invalid_argument("Container not found; use CREATE or PUSH");
        found = containers.emplace(args[1], make_unique<Container>(type)).first;
    }
    Container& c = *found->second;
    if (create) return {"OK", true};

    if (type == 'M') {
        if (op == "MPUSH") { pushBack(c.array, valA); return {valA, true}; }
        if (op == "MINSERT") { insertAt(c.array, a, valB); return {valB, true}; }
        if (op == "MGET") return {getAt(c.array, a), false};
        if (op == "MDEL") return {eraseAt(c.array, a), true};
        if (op == "MSET") { setAt(c.array, a, valB); return {valB, true}; }
        if (op == "MLEN") return {to_string(arrayLength(c.array)), false};
    }

    if (type == 'F' || type == 'L') {
        auto get = [&](int index) { return type == 'F' ? getSingly(c.singly, index) : getDoubly(c.doubly, index); };
        auto add = [&](int index, const string& value) { if (type == 'F') insertSingly(c.singly, index, value); else insertDoubly(c.doubly, index, value); };
        auto erase = [&](int index) { return type == 'F' ? eraseSingly(c.singly, index) : eraseDoubly(c.doubly, index); };
        auto length = [&] { return type == 'F' ? singlyLength(c.singly) : doublyLength(c.doubly); };

        if (op == "LPUSHMANY" || op == "LPUSHFRONTMANY") {
            vector<string> values(args.begin() + 2, args.end());
            if (op == "LPUSHMANY") {
                for (const string& value : values) pushBackDoubly(c.doubly, value);
            } else {
                for (auto it = values.rbegin(); it != values.rend(); ++it) pushFrontDoubly(c.doubly, *it);
            }
            return {format(values), true};
        }

        if (action == "PUSH" || action == "PUSHBACK") {
            if (type == 'F') pushBack(c.singly, valA); else pushBackDoubly(c.doubly, valA);
            return {valA, true};
        }
        if (action == "PUSHFRONT") { add(0, valA); return {valA, true}; }

        if (action == "PUSHBEFORE" || action == "PUSHAFTER") {
            int idx = type == 'F' ? findSingly(c.singly, valA) : findDoubly(c.doubly, valA);
            if (idx == -1) throw invalid_argument("Element not found");
            add(idx + (action == "PUSHAFTER" ? 1 : 0), valB);
            return {valB, true};
        }

        if (action == "GET") return {get(number(valA)), false};
        if (action == "FIND") return {to_string(type == 'F' ? findSingly(c.singly, valA) : findDoubly(c.doubly, valA)), false};
        if (action == "LEN") return {to_string(length()), false};
        if (action == "REVERSE") return {format(c.values(true)), false};
        if (action == "DELVAL") {
            bool removed = type == 'F' ? eraseSinglyValue(c.singly, valA) : eraseDoublyValue(c.doubly, valA);
            return {removed ? "TRUE" : "FALSE", removed};
        }
        int index = action == "DEL" ? number(valA) : 0;
        if (action == "DELFRONT") index = 0;
        if (action == "DELBACK") {
            if (type == 'L') return {popBackDoubly(c.doubly), true};
            index = length() - 1;
        }
        if (action == "DELBEFORE" || action == "DELAFTER") {
            int target = type == 'F' ? findSingly(c.singly, valA) : findDoubly(c.doubly, valA);
            if (target == -1) throw invalid_argument("Element not found");
            index = target + (action == "DELAFTER" ? 1 : -1);
        }
        return {erase(index), true};
    }

    if (type == 'S') {
        if (op == "SPUSH") { push(c.stack, valA); return {valA, true}; }
        if (op == "SPOP") return {pop(c.stack), true};
        if (!c.stack) throw out_of_range("Empty stack");
        return {c.stack->data, false};
    }
    if (type == 'Q') {
        if (op == "QPUSH") { pushQueue(c.queue, valA); return {valA, true}; }
        if (op == "QPOP") return {popQueue(c.queue), true};
        if (!c.queue.head) throw out_of_range("Empty queue");
        return {c.queue.head->data, false};
    }

    if (op == "TSHOW") return {treeDiagram(c.tree), false};
    if (op == "TFIND") {
        int value = number(valA);
        return {searchAVL(c.tree, value) ? "TRUE" : "FALSE", false};
    }
    bool exists = searchAVL(c.tree, a);
    if (op == "TINSERT") { c.tree = insert(c.tree, a); return {exists ? "FALSE" : "TRUE", !exists}; }
    if (op == "TDEL") { c.tree = remove(c.tree, a); return {exists ? "TRUE" : "FALSE", exists}; }
    return {exists ? "TRUE" : "FALSE", false};
}
