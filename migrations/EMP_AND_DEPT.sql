CREATE TABLE dept (
  deptno     NUMBER(2,0),
  dname      VARCHAR2(14),
  loc        VARCHAR2(13),
  CONSTRAINT pk_dept PRIMARY KEY (deptno)
);

CREATE TABLE emp (
  empno    NUMBER(4,0),
  ename    VARCHAR2(10),
  job      VARCHAR2(9),
  mgr      NUMBER(4,0),
  hiredate DATE,
  sal      NUMBER(7,2),
  comm     NUMBER(7,2),
  deptno   NUMBER(2,0),
  CONSTRAINT pk_emp PRIMARY KEY (empno),
  CONSTRAINT fk_deptno FOREIGN KEY (deptno) REFERENCES dept(deptno)
);
INSERT INTO dept (deptno, dname, loc) VALUES (10, 'ACCOUNTING', 'NEW YORK');
INSERT INTO dept VALUES (20, 'RESEARCH', 'DALLAS');
INSERT INTO dept VALUES (30, 'SALES', 'CHICAGO');
INSERT INTO dept VALUES (40, 'OPERATIONS', 'BOSTON');
INSERT INTO emp VALUES (
  7839, 'KING', 'PRESIDENT', null,
  TO_DATE('17-11-1981','dd-mm-yyyy'),
  5000, null, 10
);

INSERT INTO emp VALUES (
  7698, 'BLAKE', 'MANAGER', 7839,
  TO_DATE('01-05-1981','dd-mm-yyyy'),
  2850, null, 30
);

INSERT INTO emp VALUES (
  7782, 'CLARK', 'MANAGER', 7839,
  TO_DATE('09-06-1981','dd-mm-yyyy'),
  2450, null, 10
);

INSERT INTO emp VALUES (
  7566, 'JONES', 'MANAGER', 7839,
  TO_DATE('02-04-1981','dd-mm-yyyy'),
  2975, null, 20
);

INSERT INTO emp VALUES (
  7788, 'SCOTT', 'ANALYST', 7566,
  TO_DATE('13-07-87','dd-mm-rr') - 85,
  3000, null, 20
);

INSERT INTO emp VALUES (
  7902, 'FORD', 'ANALYST', 7566,
  TO_DATE('03-12-1981','dd-mm-yyyy'),
  3000, null, 20
);

INSERT INTO emp VALUES (
  7369, 'SMITH', 'CLERK', 7902,
  TO_DATE('17-12-1980','dd-mm-yyyy'),
  800, null, 20
);

INSERT INTO emp VALUES (
  7499, 'ALLEN', 'SALESMAN', 7698,
  TO_DATE('20-02-1981','dd-mm-yyyy'),
  1600, 300, 30
);

INSERT INTO emp VALUES (
  7521, 'WARD', 'SALESMAN', 7698,
  TO_DATE('22-02-1981','dd-mm-yyyy'),
  1250, 500, 30
);

INSERT INTO emp VALUES (
  7654, 'MARTIN', 'SALESMAN', 7698,
  TO_DATE('28-09-1981','dd-mm-yyyy'),
  1250, 1400, 30
);

INSERT INTO emp VALUES (
  7844, 'TURNER', 'SALESMAN', 7698,
  TO_DATE('08-09-1981','dd-mm-yyyy'),
  1500, 0, 30
);

INSERT INTO emp VALUES (
  7876, 'ADAMS', 'CLERK', 7788,
  TO_DATE('13-07-87','dd-mm-rr') - 51,
  1100, null, 20
);

INSERT INTO emp VALUES (
  7900, 'JAMES', 'CLERK', 7698,
  TO_DATE('03-12-1981','dd-mm-yyyy'),
  950, null, 30
);

INSERT INTO emp VALUES (
  7934, 'MILLER', 'CLERK', 7782,
  TO_DATE('23-01-1982','dd-mm-yyyy'),
  1300, null, 10
);
SELECT ename, dname, job, empno, hiredate, loc
FROM emp
JOIN dept ON emp.deptno = dept.deptno
ORDER BY ename;
SELECT dname, COUNT(*) AS count_of_employees
FROM dept
JOIN emp ON dept.deptno = emp.deptno
GROUP BY dname
ORDER BY count_of_employees DESC;
SELECT empno, ename,
       XMLELEMENT("Employee",
         XMLForest(empno, ename, job, deptno, sal, comm)
       ) AS emp_xml
FROM emp;
