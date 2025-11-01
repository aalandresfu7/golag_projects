var Employee = /** @class */ (function () {
    function Employee(name, id) {
        this.id = id;
        this.name = name;
    }
    Employee.prototype.getName = function () {
        return this.name;
    };
    Employee.prototype.setName = function (name) {
        this.name = name;
    };
    Employee.prototype.getId = function () {
        return this.id;
    };
    Employee.prototype.setId = function (id) {
        this.id = id;
    };
    return Employee;
}());
var employee = new Employee("Name", 1);
employee.setId(1);
employee.setName('Name');
console.log(employee.getId());
console.log(employee.getName());
